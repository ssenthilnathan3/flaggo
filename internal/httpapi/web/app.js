const $ = (id) => document.getElementById(id);

function scopePath() {
  return `/api/v1/projects/${encodeURIComponent($('project').value.trim())}/environments/${encodeURIComponent($('environment').value.trim())}`;
}

function headers() {
  const result = { 'Content-Type': 'application/json' };
  const token = $('token').value;
  if (token) result.Authorization = `Bearer ${token}`;
  return result;
}

async function request(path, options = {}) {
  const response = await fetch(path, { ...options, headers: { ...headers(), ...(options.headers || {}) } });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || `${response.status} ${response.statusText}`);
  return body;
}

function notify(message, error = false) {
  const element = $('message');
  element.hidden = !message;
  element.textContent = message;
  element.classList.toggle('error', error);
}

function render(environment) {
  $('version').textContent = `Version ${environment.version}`;
  $('status').textContent = `${environment.project} / ${environment.environment}`;
  const container = $('flags');
  container.replaceChildren();
  const flags = Object.values(environment.flags || {}).sort((a, b) => a.key.localeCompare(b.key));
  if (!flags.length) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 4;
    cell.className = 'empty';
    cell.textContent = 'No flags.';
    row.append(cell);
    container.append(row);
    return;
  }
  for (const flag of flags) {
    const row = $('flag-template').content.firstElementChild.cloneNode(true);
    row.querySelector('strong').textContent = flag.key;
    row.querySelector('small').textContent = flag.description || '';
    row.querySelector('.state').textContent = flag.enabled ? 'Enabled' : 'Disabled';
    row.querySelector('.rollout').textContent = `${flag.rollout}%`;
    row.querySelector('.edit').onclick = () => editFlag(flag);
    row.querySelector('.delete').onclick = () => deleteFlag(flag.key);
    container.append(row);
  }
}

async function loadEnvironment() {
  try {
    notify('');
    render(await request(scopePath()));
  } catch (error) {
    notify(error.message, true);
  }
}

function editFlag(flag) {
  $('flag-key').value = flag.key;
  $('description').value = flag.description || '';
  $('enabled').checked = flag.enabled;
  $('rollout').value = flag.rollout;
  $('flag-key').focus();
}

async function deleteFlag(key) {
  if (!confirm(`Delete ${key}?`)) return;
  try {
    render(await request(`${scopePath()}/flags/${encodeURIComponent(key)}`, { method: 'DELETE' }));
    notify(`${key} deleted.`);
  } catch (error) {
    notify(error.message, true);
  }
}

$('flag-form').onsubmit = async (event) => {
  event.preventDefault();
  const key = $('flag-key').value.trim();
  try {
    const environment = await request(`${scopePath()}/flags/${encodeURIComponent(key)}`, {
      method: 'PUT',
      body: JSON.stringify({
        description: $('description').value.trim(),
        enabled: $('enabled').checked,
        rollout: Number($('rollout').value)
      })
    });
    render(environment);
    notify(`${key} saved.`);
    event.target.reset();
    $('rollout').value = 100;
  } catch (error) {
    notify(error.message, true);
  }
};

$('load').onclick = loadEnvironment;
