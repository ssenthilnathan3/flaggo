const $ = (id) => document.getElementById(id);
const state = { environment: null };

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
  element.style.background = error ? '#351d20' : '#1d3020';
  element.style.color = error ? '#ff9a9a' : '#b6f36b';
}
function render(environment) {
  state.environment = environment;
  $('version').textContent = `Version ${environment.version}`;
  $('status').textContent = `${environment.project} / ${environment.environment}`;
  const container = $('flags');
  container.replaceChildren();
  const flags = Object.values(environment.flags || {}).sort((a, b) => a.key.localeCompare(b.key));
  container.classList.toggle('empty', flags.length === 0);
  if (!flags.length) {
    container.textContent = 'No flags yet. Create the first one.';
    return;
  }
  for (const flag of flags) {
    const card = $('flag-template').content.firstElementChild.cloneNode(true);
    card.querySelector('h3').textContent = flag.key;
    card.querySelector('p').textContent = flag.description || 'No description';
    card.querySelector('.state').textContent = flag.enabled ? 'Enabled' : 'Disabled';
    card.querySelector('.rollout').textContent = `${flag.rollout}% rollout`;
    card.querySelector('.edit').onclick = () => editFlag(flag);
    card.querySelector('.delete').onclick = () => deleteFlag(flag.key);
    container.append(card);
  }
}
async function loadEnvironment() {
  try { notify(''); render(await request(scopePath())); }
  catch (error) { notify(error.message, true); }
}
function editFlag(flag) {
  $('flag-key').value = flag.key;
  $('description').value = flag.description || '';
  $('enabled').checked = flag.enabled;
  $('rollout').value = flag.rollout;
  $('rollout-value').textContent = `${flag.rollout}%`;
  $('flag-key').focus();
}
async function deleteFlag(key) {
  if (!confirm(`Delete ${key}?`)) return;
  try { render(await request(`${scopePath()}/flags/${encodeURIComponent(key)}`, { method: 'DELETE' })); notify(`${key} deleted.`); }
  catch (error) { notify(error.message, true); }
}
$('flag-form').onsubmit = async (event) => {
  event.preventDefault();
  const key = $('flag-key').value.trim();
  try {
    const environment = await request(`${scopePath()}/flags/${encodeURIComponent(key)}`, {
      method: 'PUT',
      body: JSON.stringify({ description: $('description').value.trim(), enabled: $('enabled').checked, rollout: Number($('rollout').value) })
    });
    render(environment); notify(`${key} saved.`); event.target.reset(); $('rollout').value = 100; $('rollout-value').textContent = '100%';
  } catch (error) { notify(error.message, true); }
};
$('rollout').oninput = (event) => { $('rollout-value').textContent = `${event.target.value}%`; };
$('load').onclick = loadEnvironment;
$('refresh').onclick = loadEnvironment;
