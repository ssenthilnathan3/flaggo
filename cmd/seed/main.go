package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ssenthilnathan3/flaggo/internal/config"
	"github.com/ssenthilnathan3/flaggo/internal/domain"
	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
)

type seedJob struct {
	project     string
	environment string
}

func main() {
	projects := flag.Int("projects", 10, "number of projects")
	environments := flag.Int("environments", 4, "environments per project")
	flagsPerEnvironment := flag.Int("flags", 250, "flags per environment")
	workers := flag.Int("workers", 4, "concurrent environment writers")
	prefix := flag.String("prefix", "scale", "project name prefix")
	flag.Parse()

	if *projects < 1 || *environments < 1 || *flagsPerEnvironment < 1 || *workers < 1 {
		log.Fatal("projects, environments, flags, and workers must be positive")
	}
	if err := domain.ValidateIdentifier("project prefix", *prefix); err != nil {
		log.Fatal(err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	client := kvgo.NewClient(cfg.KVGOEndpoints, &http.Client{Timeout: 30 * time.Second}, cfg.KVGOAuthToken)
	jobs := make(chan seedJob)
	errorsChannel := make(chan error, *workers)
	var completed atomic.Int64
	var group sync.WaitGroup

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for range *workers {
		group.Add(1)
		go func() {
			defer group.Done()
			for job := range jobs {
				value := buildEnvironment(job.project, job.environment, *flagsPerEnvironment)
				encoded, err := json.Marshal(value)
				if err == nil {
					key := fmt.Sprintf("flaggo:%s:%s", job.project, job.environment)
					err = putWithRetry(ctx, client, key, string(encoded))
				}
				if err != nil {
					select {
					case errorsChannel <- fmt.Errorf("seed %s/%s: %w", job.project, job.environment, err):
					default:
					}
					cancel()
					return
				}
				count := completed.Add(1)
				log.Printf("seeded %s/%s (%d environments complete)", job.project, job.environment, count)
			}
		}()
	}

sendJobs:
	for projectIndex := 1; projectIndex <= *projects; projectIndex++ {
		project := fmt.Sprintf("%s-%02d", *prefix, projectIndex)
		for environmentIndex := 1; environmentIndex <= *environments; environmentIndex++ {
			job := seedJob{project: project, environment: environmentName(environmentIndex)}
			select {
			case jobs <- job:
			case <-ctx.Done():
				break sendJobs
			}
		}
	}
	close(jobs)
	group.Wait()
	close(errorsChannel)
	if err := <-errorsChannel; err != nil {
		log.Fatal(err)
	}

	totalEnvironments := *projects * *environments
	totalFlags := totalEnvironments * *flagsPerEnvironment
	log.Printf("complete: %d projects, %d environments, %d flags", *projects, totalEnvironments, totalFlags)
}

func putWithRetry(ctx context.Context, client *kvgo.Client, key, value string) error {
	var lastErr error
	for attempt := 1; attempt <= 12; attempt++ {
		if err := client.Put(ctx, key, value); err == nil {
			return nil
		} else {
			lastErr = err
		}
		delay := time.Duration(attempt) * 100 * time.Millisecond
		if delay > time.Second {
			delay = time.Second
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	return lastErr
}

func buildEnvironment(project, environment string, flagCount int) domain.Environment {
	now := time.Now().UTC()
	value := domain.NewEnvironment(project, environment)
	value.Version = 1
	value.UpdatedAt = now
	for index := 1; index <= flagCount; index++ {
		key := fmt.Sprintf("feature-%04d", index)
		value.Flags[key] = domain.Flag{
			Key:         key,
			Description: fmt.Sprintf("Generated feature flag %d", index),
			Enabled:     index%5 != 0,
			Rollout:     (index * 17) % 101,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}
	return value
}

func environmentName(index int) string {
	names := []string{"development", "staging", "production", "canary"}
	if index <= len(names) {
		return names[index-1]
	}
	return fmt.Sprintf("environment-%02d", index)
}
