import { EventsOn } from '../wailsjs/runtime/runtime.js';
import './terminal.js';
const leafLogoUrl = new URL('./assets/environmentos-leaf-transparent.png', import.meta.url).href;
(()=>{
 const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];
 const api=()=>window.go?.main?.App;
 const toast=(msg)=>{const t=$('#toast');t.textContent=msg;t.classList.add('show');setTimeout(()=>t.classList.remove('show'),2400)};
 const esc=v=>String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
 const fmtDate=v=>{try{return new Date(v).toLocaleString()}catch{return v||''}};
 let currentPage='overview',dashboard=null,knownProjects=[],currentProjectId='',projectProfile=null;
 async function call(method,...args){const a=api();if(!a||!a[method])throw new Error('Desktop bridge is not ready.');return await a[method](...args)}
 function error(err){console.error(err);toast(err?.message||String(err))}
 function page(name){currentPage=name;$$('.page').forEach(x=>x.classList.remove('active'));$('#page-'+name)?.classList.add('active');$$('.nav-item').forEach(x=>x.classList.toggle('active',x.dataset.page===name));const labels={overview:'Project overview',intelligence:'Code intelligence',memory:'Engineering memory',agents:'AI environment',integrations:'Infrastructure integrations',changes:'Change intelligence',timeline:'Timeline & replay'};$('#page-title').textContent=labels[name];$('#crumb').textContent='ENVIRONMENT / '+name.toUpperCase().replaceAll('-',' ');if(name==='intelligence')loadStructure();if(name==='memory')loadMemories();if(name==='integrations')loadIntegrations();if(name==='changes')loadImpact();if(name==='timeline')loadTimeline();if(name==='agents')loadMCP()}
 function renderEvents(items,target){if(!items?.length){target.innerHTML='<div class="empty-state">No recorded activity yet.</div>';return}target.innerHTML=items.map(x=>`<div class="event-row"><i class="event-mark"></i><div><strong>${esc(x.title)}</strong><small>${esc(x.type)}  |  ${esc(fmtDate(x.occurredAt))}</small></div></div>`).join('')}
 function renderProjectPicker(){
 const panel=$('#project-switcher');
 if(!panel)return;

 if(!knownProjects.length){
  panel.innerHTML='<div class="empty-state">No projects registered yet. Open a local project folder to begin.</div><button class="btn btn-primary" id="picker-open" type="button">Browse for a project</button>';
  return;
 }

 panel.innerHTML='<div class="project-choice-list">'+knownProjects.map(p=>`<button type="button" class="project-choice ${p.id===currentProjectId?'selected':''}" data-project-id="${esc(p.id)}"><strong>${esc(p.name)}</strong><small>${esc(p.rootPath)}</small></button>`).join('')+'</div><button class="btn btn-secondary" id="picker-open" type="button">Open another folder</button>';
}

function renderProjectProfile(profile,d){
 const panel=$('#project-profile-grid');
 const p=d?.project;

 panel.hidden=!p;
 if(!p)return;

 $('#project-logo').src=profile?.logoDataUrl||leafLogoUrl;
 $('#project-logo').alt=profile?.logoPath?`${p.name} logo`:'Environment OS leaf';
 $('#profile-title').textContent=p.name||'Project';
 $('#profile-subtitle').textContent=p.rootPath||'';
 $('#profile-description').textContent=profile?.description||'No project description was found in the supported manifests.';

 const ecosystems=profile?.ecosystems||[];
 $('#project-ecosystems').innerHTML=ecosystems.length
  ?ecosystems.map(x=>`<span class="profile-tag">${esc(x)}</span>`).join('')
  :'<span class="profile-tag">No ecosystem manifest detected</span>';

 $('#profile-manifests').textContent=profile?.manifestCount
  ?`${profile.manifestCount} supported manifest${profile.manifestCount===1?'':'s'} inspected`
  :'No supported dependency manifest found';

 const dependencies=profile?.dependencies||[];
 $('#dependency-count').textContent=profile?.dependencyCount??dependencies.length;

 $('#dependency-list').innerHTML=dependencies.length
  ?dependencies.slice(0,8).map(x=>`<div class="profile-row"><div><strong>${esc(x.name)}</strong><small>${esc(x.source)}  |  ${esc(x.scope)}</small></div><span>${esc(x.version||'unspecified')}</span></div>`).join('')
  +(dependencies.length>8?`<div class="profile-more">And ${dependencies.length-8} more.</div>`:'')
  :'<div class="empty-state">No dependencies were discovered in the supported manifests. Code relationships remain available in Code structure.</div>';

 const integrations=d.integrations||[];
 $('#connections-count').textContent=integrations.length;

 const adapterShortcuts=[
  ['github','GitHub'],
  ['postgres','PostgreSQL'],
  ['docker','Docker'],
  ['supabase','Supabase']
 ].map(([provider,name])=>`<button type="button" class="profile-connect" data-open-provider="${provider}">+ ${name}</button>`).join('');

 const connectedRows=integrations.slice(0,5).map(x=>{
  const status=String(x.lastStatus||(x.enabled?'configured':'pending')).toLowerCase();
  return `<div class="profile-row"><div><strong>${esc(x.displayName||x.provider)}</strong><small>${esc(x.lastMessage||'Configured connection')}</small></div><span class="status ${esc(status)}">${esc(status)}</span></div>`;
 }).join('');

 $('#connections-list').innerHTML=
  (connectedRows||'<div class="empty-state">No services are connected to this project yet.</div>')+
  `<div class="adapter-shortcuts">${adapterShortcuts}</div>`;
}
// ENVIRONMENTOS_INTERACTIVE_WORKSPACE_V1
let environmentSelectedNode = 'project';
let environmentSelectedService = 'github';
let environmentConnectorQuery = '';
let environmentRefreshInProgress = false;

const environmentServiceDefinitions = [
  { id:'github', name:'GitHub', category:'Source control', adapter:true, repo:true, description:'Read repository metadata from GitHub.', requirement:'Provide owner/repository. Public repositories can be checked without a token; GITHUB_TOKEN enables authenticated access.', scope:'Read-only repository metadata. No source changes or write operations.', inputLabel:'Repository', inputPlaceholder:'owner/repository' },
  { id:'gitlab', name:'GitLab', category:'Source control', adapter:true, repo:true, description:'Inspect a GitLab project and its default branch.', requirement:'Provide group/project. GITLAB_TOKEN can authenticate private-project access; public projects can be checked without it.', scope:'Read-only project metadata.', inputLabel:'Project path', inputPlaceholder:'group/project' },
  { id:'bitbucket', name:'Bitbucket', category:'Source control', adapter:true, repo:true, description:'Inspect a Bitbucket Cloud repository.', requirement:'Provide workspace/repository. BITBUCKET_TOKEN can authenticate private-repository access.', scope:'Read-only repository metadata.', inputLabel:'Repository', inputPlaceholder:'workspace/repository' },
  { id:'postgres', name:'PostgreSQL', category:'Databases', adapter:true, description:'Inspect a PostgreSQL server and visible table counts.', requirement:'Set ENVOS_POSTGRES_DSN in the Environment OS process environment. Use a dedicated read-only database role.', scope:'Read-only session and metadata queries.' },
  { id:'mysql', name:'MySQL', category:'Databases', adapter:true, description:'Check a MySQL-compatible server through the local MySQL client.', requirement:'Install the mysql client and configure its local option file or environment-based credentials. The check runs SELECT VERSION().', scope:'Read-only version query. No schema or data changes.' },
  { id:'redis', name:'Redis', category:'Databases', adapter:true, description:'Check Redis availability using redis-cli.', requirement:'Install redis-cli. Configure connection options and REDISCLI_AUTH in the process environment when authentication is required.', scope:'PING command only. No key reads or writes.' },
  { id:'mongodb', name:'MongoDB', category:'Databases', adapter:false, description:'MongoDB connector catalogue entry.', requirement:'A dedicated MongoDB adapter and secure URI handling are not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'docker', name:'Docker', category:'Containers', adapter:true, description:'Inspect Docker Engine information and running containers.', requirement:'Install Docker CLI and make the Docker Engine available to the current Windows user.', scope:'Read-only engine and container listing.' },
  { id:'kubernetes', name:'Kubernetes', category:'Infrastructure', adapter:true, description:'Inspect the current Kubernetes context and namespace inventory.', requirement:'Install kubectl and configure a context with permission to list namespaces.', scope:'Read-only context and namespace listing.' },
  { id:'terraform', name:'Terraform', category:'Infrastructure', adapter:true, description:'Inspect the Terraform workspace for the selected project.', requirement:'Install Terraform and initialise the project separately when required. Environment OS does not run init, plan or apply.', scope:'Read-only version and workspace inspection.' },
  { id:'supabase', name:'Supabase', category:'Backend platforms', adapter:true, description:'Inspect local Supabase CLI project status.', requirement:'Install the Supabase CLI and configure a local Supabase project in the selected repository.', scope:'Reads local CLI status. No remote project mutation.' },
  { id:'firebase', name:'Firebase', category:'Backend platforms', adapter:true, description:'Check Firebase CLI authentication and project access.', requirement:'Install Firebase CLI and authenticate using its supported login flow.', scope:'Read-only project listing.' },
  { id:'aws', name:'AWS', category:'Cloud', adapter:true, description:'Verify the active AWS identity through AWS STS.', requirement:'Install AWS CLI and configure a profile, environment credentials or IAM Identity Center session.', scope:'Read-only sts:GetCallerIdentity request.' },
  { id:'cloudflare', name:'Cloudflare', category:'Cloud', adapter:true, description:'Verify Cloudflare Wrangler authentication.', requirement:'Install Wrangler and authenticate with its supported browser login flow or API token.', scope:'Identity verification only.' },
  { id:'vercel', name:'Vercel', category:'Deployment', adapter:true, description:'Verify the Vercel CLI account session.', requirement:'Install Vercel CLI and authenticate using its browser login flow.', scope:'Identity verification only.' },
  { id:'netlify', name:'Netlify', category:'Deployment', adapter:true, description:'Inspect the Netlify CLI account and site context.', requirement:'Install Netlify CLI and authenticate using its supported login flow.', scope:'Read-only status inspection.' },
  { id:'azure', name:'Microsoft Azure', category:'Cloud', adapter:false, description:'Azure connector catalogue entry.', requirement:'A dedicated Azure adapter and authentication flow are not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'gcp', name:'Google Cloud', category:'Cloud', adapter:false, description:'Google Cloud connector catalogue entry.', requirement:'A dedicated Google Cloud adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'sentry', name:'Sentry', category:'Monitoring', adapter:false, description:'Sentry connector catalogue entry.', requirement:'A scoped Sentry API adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'grafana', name:'Grafana', category:'Monitoring', adapter:false, description:'Grafana connector catalogue entry.', requirement:'A Grafana API adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'datadog', name:'Datadog', category:'Monitoring', adapter:false, description:'Datadog connector catalogue entry.', requirement:'A scoped Datadog API adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'slack', name:'Slack', category:'Collaboration', adapter:false, description:'Slack connector catalogue entry.', requirement:'A Slack OAuth app and scoped adapter are not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'discord', name:'Discord', category:'Collaboration', adapter:false, description:'Discord connector catalogue entry.', requirement:'A Discord integration adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'linear', name:'Linear', category:'Planning', adapter:false, description:'Linear connector catalogue entry.', requirement:'A Linear OAuth adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' },
  { id:'jira', name:'Jira', category:'Planning', adapter:false, description:'Jira connector catalogue entry.', requirement:'A Jira OAuth adapter is not installed yet.', scope:'Not connectable until its adapter is installed.' }
];

function environmentProjectValue(project, key, fallback = '') {
  if (!project) return fallback;
  const value = project[key];
  return value === undefined || value === null ? fallback : value;
}

function environmentDependencyName(item) {
  if (typeof item === 'string') return item;
  return item?.name || item?.module || item?.package || item?.id || item?.path || 'Dependency';
}

function environmentDependencyVersion(item) {
  if (!item || typeof item === 'string') return '';
  return item.version || item.versionConstraint || item.requirement || '';
}

function environmentIntegration(provider) {
  const items = Array.isArray(dashboard?.integrations) ? dashboard.integrations : [];
  return items.find(item => String(item.provider || '').toLowerCase() === provider) || null;
}

/* ENVOS_CONNECTION_DETECTED_STATE_V4 */
function environmentStatusLabel(integration, detected = null, definition = null) {
  if (integration?.enabled) {
    const status = String(integration.lastStatus || '').toLowerCase();

    if (['ok', 'healthy', 'connected', 'success'].includes(status)) return 'Verified';
    if (['error', 'failed', 'unavailable'].includes(status)) return 'Check failed';
    if (['needs_configuration', 'not_configured'].includes(status)) return 'Needs configuration';

    return 'Configured  |  check required';
  }

  if (detected) return 'Detected in project';
  if (definition && !definition.adapter) return 'Not ready';

  return 'Not connected';
}
function environmentStatusClass(status) {
  const normalized = String(status || '').toLowerCase().replace(/[\s-]+/g, '_');

  if (['ok', 'healthy', 'connected', 'success', 'verified'].includes(normalized)) return 'is-good';
  if (['error', 'failed', 'unavailable', 'check_failed'].includes(normalized)) return 'is-bad';
  if (['detected_in_project', 'detected'].includes(normalized)) return 'is-detected';

  if ([
    'not_ready',
    'adapter_not_installed',
    'unsupported',
    'not_available',
    'needs_configuration',
    'not_configured'
  ].includes(normalized)) return 'is-warn';

  return 'is-neutral';
}
function environmentDetectedService(provider) {
  const items = Array.isArray(projectProfile?.detectedServices) ? projectProfile.detectedServices : [];
  return items.find(item => String(item.id || '').toLowerCase() === provider) || null;
}
function environmentNodeButton(id, label, value, description, position, active) {
  return `<button type="button" class="env-map-node ${position} ${active ? 'is-selected' : ''}" data-env-node="${id}" aria-pressed="${active ? 'true' : 'false'}">
    <span class="env-node-label">${label}</span><strong>${esc(value)}</strong><small>${description}</small>
  </button>`;
}

function renderEnvironmentMap(d, profile) {
  const project = d?.project || {};
  const projects = Array.isArray(knownProjects) ? knownProjects : [];

  const fileCount = Number(d?.fileCount || 0);
  const symbolCount = Number(d?.symbolCount || 0);
  const edgeCount = Number(d?.edgeCount || 0);
  const dependencyCount = Number(
    profile?.dependencyCount ?? profile?.dependencies?.length ?? 0
  );

  const integrationCount = (
    Array.isArray(d?.integrations) ? d.integrations : []
  ).filter(item =>
    item.enabled &&
    environmentStatusClass(item.lastStatus) === 'is-good'
  ).length;

  const memoryCount = Number(d?.memoryCount || 0);
  const eventCount = Number(d?.eventCount || 0);

  const projectChoices = projects.map(item => {
    const id = String(item.id || '');
    const selected = id === String(currentProjectId);
    const name = item.name || item.rootPath || 'Unnamed project';

    return `<button
      type="button"
      class="env-project-choice ${selected ? 'is-current' : ''}"
      data-env-select-project="${esc(id)}"
      aria-pressed="${selected ? 'true' : 'false'}">
      <span class="env-project-choice-copy">
        <strong>${esc(name)}</strong>
        <small>${esc(item.rootPath || '')}</small>
      </span>
      ${selected ? '<span class="env-project-current">CURRENT</span>' : ''}
    </button>`;
  }).join('');

  const root = $('#environment-map');
  if (!root) return;

  document.querySelector('[data-env-project-portal]')?.remove();

  root.innerHTML = `
    <div class="env-map-heading">
      <div>
        <span class="env-eyebrow">PROJECT OVERVIEW</span>
        <p>Select an area to inspect its project evidence. Use the leaf in the toolbar to switch projects.</p>
      </div>
      <span class="env-map-live"><i></i> Local project context</span>
    </div>

    <div class="env-map-canvas" role="group" aria-label="Interactive project map">
      <svg class="env-map-lines" viewBox="0 0 900 440" preserveAspectRatio="none" aria-hidden="true">
        <path d="M450 220 C345 160 265 110 145 95"/>
        <path d="M450 220 C560 160 650 110 755 95"/>
        <path d="M450 220 C330 225 250 225 125 225"/>
        <path d="M450 220 C570 225 660 225 775 225"/>
        <path d="M450 220 C355 295 280 340 180 355"/>
        <path d="M450 220 C550 295 630 340 720 355"/>
      </svg>

      ${environmentNodeButton(
        'code',
        'CODE',
        fileCount.toLocaleString(),
        `${symbolCount.toLocaleString()} symbols`,
        'env-node-code',
        environmentSelectedNode === 'code'
      )}

      ${environmentNodeButton(
        'packages',
        'PACKAGES',
        dependencyCount.toLocaleString(),
        'Detected dependencies',
        'env-node-packages',
        environmentSelectedNode === 'packages'
      )}

      ${environmentNodeButton(
        'connections',
        'CONNECTIONS',
        integrationCount.toLocaleString(),
        'Verified connections',
        'env-node-connections',
        environmentSelectedNode === 'connections'
      )}

      ${environmentNodeButton(
        'memory',
        'MEMORY',
        memoryCount.toLocaleString(),
        'Engineering memories',
        'env-node-memory',
        environmentSelectedNode === 'memory'
      )}

      ${environmentNodeButton(
        'activity',
        'ACTIVITY',
        eventCount.toLocaleString(),
        'Recorded events',
        'env-node-activity',
        environmentSelectedNode === 'activity'
      )}

      <div class="env-project-anchor" data-env-project-control>
        <div
          class="env-map-project env-project-identity"
          role="group"
          aria-label="Current project identity">

          <span class="env-project-mark">
            ${profile?.logoDataUrl ? `<img class="env-project-logo" src="${esc(profile.logoDataUrl)}" alt="">` : `<span class="env-project-terminal-mark" aria-hidden="true"><b>$_</b></span>`}
          </span>

          <span class="env-project-identity-copy">
            <strong>${esc(project.name || 'Discover projects')}</strong>
            <small>${project.id ? 'Inspect the mapped engineering environment' : 'Open a project to begin'}</small>
          </span>
        </div>


<div
          class="env-project-menu"
          id="environment-project-menu"
          data-env-project-menu
          hidden>

          <div class="env-project-menu-heading">
            <div>
              <strong>Your projects</strong>
              <small>${projects.length} ${projects.length === 1 ? 'project' : 'projects'} registered</small>
            </div>
          </div>

          <div class="env-project-list">
            ${projectChoices || '<div class="env-project-empty">No projects registered yet.</div>'}
          </div>

          <button
            type="button"
            class="env-project-add"
            data-env-action="open-project">
            Open a project folder
          </button>
        </div>
      </div>
    </div>

    <div class="env-map-legend">
      <span><i class="env-legend-dot"></i> Indexed project data</span>
      <span>${edgeCount.toLocaleString()} inferred code relationships</span>
    </div>`;

  const projectMenu = root.querySelector('[data-env-project-menu]');

  if (projectMenu) {
    projectMenu.dataset.envProjectPortal = 'true';
    document.body.append(projectMenu);
  }
}

function renderEnvironmentInspector(d, profile) {
  const host = $('#environment-inspector');
  if (!host) return;
  const project = d?.project || {};
  const dependencies = Array.isArray(profile?.dependencies) ? profile.dependencies : [];
  const integrations = Array.isArray(d?.integrations) ? d.integrations : [];
  const memories = Array.isArray(d?.recentMemories) ? d.recentMemories : [];
  const events = Array.isArray(d?.recentEvents) ? d.recentEvents : [];
  let title = 'Project';
  let eyebrow = 'SELECTED NODE';
  let body = '';
  let action = '';

  if (environmentSelectedNode === 'code') {
    title = 'Code intelligence';
    body = `<div class="env-inspector-facts"><div><strong>${Number(d?.fileCount || 0).toLocaleString()}</strong><span>Files indexed</span></div><div><strong>${Number(d?.symbolCount || 0).toLocaleString()}</strong><span>Symbols</span></div><div><strong>${Number(d?.edgeCount || 0).toLocaleString()}</strong><span>Relationships</span></div></div><p>Structural information derived from the files currently indexed for this project.</p>`;
    action = '<button type="button" class="env-text-action" data-env-page="intelligence">Open code intelligence <span aria-hidden="true">-></span></button>';
  } else if (environmentSelectedNode === 'packages') {
    title = 'Dependencies and manifests';
    const list = dependencies.slice(0, 8).map(item => `<li><span>${esc(environmentDependencyName(item))}</span><small>${esc(environmentDependencyVersion(item))}</small></li>`).join('');
    body = `<div class="env-inspector-facts"><div><strong>${Number(profile?.dependencyCount ?? dependencies.length).toLocaleString()}</strong><span>Dependencies</span></div><div><strong>${Number(profile?.manifestCount || 0).toLocaleString()}</strong><span>Manifests</span></div></div>${list ? `<ul class="env-compact-list">${list}</ul>` : '<p>No dependencies were detected in the supported project manifests.</p>'}`;
    action = '<button type="button" class="env-text-action" data-env-page="intelligence">Inspect project structure <span aria-hidden="true">-></span></button>';
  } else if (environmentSelectedNode === 'connections') {
    title = 'Connected services';
    const list = integrations.map(item => `<li><span>${esc(item.displayName || item.provider || 'Integration')}</span><small>${esc(environmentStatusLabel(item))}</small></li>`).join('');
    body = `<div class="env-inspector-facts"><div><strong>${integrations.filter(item => item.enabled).length}</strong><span>Enabled</span></div><div><strong>${integrations.length}</strong><span>Configured</span></div></div>${list ? `<ul class="env-compact-list">${list}</ul>` : '<p>No service integrations are configured for this project.</p>'}`;
    action = '<button type="button" class="env-text-action" data-env-page="integrations">Open connections <span aria-hidden="true">-></span></button>';
  } else if (environmentSelectedNode === 'memory') {
    title = 'Engineering memory';
    const list = memories.slice(0, 5).map(item => `<li><span>${esc(item.title || item.name || item.summary || 'Saved engineering memory')}</span><small>${esc(item.category || item.type || '')}</small></li>`).join('');
    body = `<div class="env-inspector-facts"><div><strong>${Number(d?.memoryCount || 0).toLocaleString()}</strong><span>Memories stored</span></div></div>${list ? `<ul class="env-compact-list">${list}</ul>` : '<p>No engineering memories have been recorded for this project yet.</p>'}`;
    action = '<button type="button" class="env-text-action" data-env-page="memory">Open engineering memory <span aria-hidden="true">-></span></button>';
  } else if (environmentSelectedNode === 'activity') {
    title = 'Project activity';
    const list = events.slice(0, 5).map(item => `<li><span>${esc(item.title || item.message || item.type || 'Project event')}</span><small>${esc(item.type || '')} ${item.occurredAt ? ` |  ${esc(fmtDate(item.occurredAt))}` : ''}</small></li>`).join('');
    body = `<div class="env-inspector-facts"><div><strong>${Number(d?.eventCount || 0).toLocaleString()}</strong><span>Events recorded</span></div></div>${list ? `<ul class="env-compact-list">${list}</ul>` : '<p>No project events have been recorded yet.</p>'}`;
    action = '<button type="button" class="env-text-action" data-env-page="timeline">Open timeline <span aria-hidden="true">-></span></button>';
  } else {
    const ecosystems = Array.isArray(profile?.ecosystems) ? profile.ecosystems : [];
    title = project.name || 'Project overview';
    const description = profile?.description || 'Environment OS is building a local, evidence-based model of this project.';
    body = `<p>${esc(description)}</p><div class="env-project-details"><div><span>Project root</span><code>${esc(project.rootPath || 'Not available')}</code></div><div><span>Branch</span><strong>${esc(project.lastBranch || 'Not detected')}</strong></div><div><span>Ecosystems</span><strong>${esc(ecosystems.length ? ecosystems.join(', ') : 'Not detected')}</strong></div></div>`;
    action = '<button type="button" class="env-text-action" data-env-page="intelligence">Explore project intelligence <span aria-hidden="true">-></span></button>';
  }

  host.innerHTML = `<div class="env-inspector-heading"><div><span class="env-eyebrow">${eyebrow}</span><h2>${esc(title)}</h2></div><span class="env-inspector-context">Live project evidence</span></div><div class="env-inspector-body">${body}</div><div class="env-inspector-footer">${action}</div>`;
}

function renderDashboard(d) {
  if (!d) return;
  dashboard = d;
  const project = d.project || {};
  const pageRoot = $('#page-overview');
  if (!pageRoot) return;

  const branch = project.lastBranch || 'No branch detected';
  const branchPill = $('#branch-pill');
  if (branchPill) branchPill.textContent = branch;
  const projectName = project.name || 'No project selected';
  const rootPath = project.rootPath || 'Open a local folder to begin';

  pageRoot.innerHTML = `
    <div class="env-overview">
      <header class="env-overview-header">
        <div class="env-overview-heading">
          <span class="env-eyebrow">ENVIRONMENT OS / PROJECT</span>
          <div class="env-overview-title-row">
            ${projectProfile?.logoDataUrl
              ? `<img class="env-overview-project-logo" src="${esc(projectProfile.logoDataUrl)}" alt="">`
              : `<span class="env-overview-terminal-mark" aria-hidden="true">$_</span>`}
            <h1>${esc(projectName)}</h1>
          </div>
          <p>${esc(rootPath)}</p>
        </div>
        <div class="env-overview-controls"><button type="button" class="env-button env-button-primary" data-env-action="scan">Reconcile project</button></div>
      </header>
      <div class="env-reconcile" id="environment-reconcile" aria-live="polite"><div class="env-reconcile-copy"><span class="env-eyebrow">RECONCILIATION</span><strong id="environment-reconcile-message">Project index is ready.</strong><small id="environment-reconcile-detail">A scan refreshes files, symbols, relationships and project metadata.</small></div><div class="env-reconcile-progress" id="environment-reconcile-progress"><span></span></div></div>
      <section class="env-map-section"><div id="environment-map"></div></section>
      <section class="env-inspector" id="environment-inspector" aria-live="polite"></section>
      <footer class="env-overview-footer"><span>Environment OS builds its view from local project evidence.</span><span id="environment-branch">${esc(branch)}</span></footer>
    </div>`;

  renderEnvironmentMap(d, projectProfile);
  renderEnvironmentInspector(d, projectProfile);
}

function renderEnvironmentProgress(progress) {
  const panel = $('#environment-reconcile');
  if (!panel) return;
  const message = $('#environment-reconcile-message');
  const detail = $('#environment-reconcile-detail');
  const bar = $('#environment-reconcile-progress span');
  if (!message || !detail || !bar) return;

  const phase = String(progress?.phase || 'working').toLowerCase();
  const labels = {
    discover: ['Discovering project files', 'Finding supported source files and manifests.'],
    index: ['Indexing project structure', 'Extracting symbols, imports and searchable evidence.'],
    relationships: ['Resolving relationships', 'Connecting evidence found across project files.'],
    persist: ['Saving project index', 'Persisting the refreshed local project model.'],
    complete: ['Project reconciliation complete', 'The project index has been refreshed.'],
    failed: ['Reconciliation failed', progress?.error || progress?.message || 'The scan could not be completed.']
  };
  const phaseInfo = labels[phase] || ['Reconciling project', progress?.message || 'Working through the project index.'];
  const percentages = { discover: 12, index: 38, relationships: 66, persist: 88, complete: 100, failed: 100 };
  message.textContent = progress?.message || phaseInfo[0];
  detail.textContent = phase === 'failed' ? phaseInfo[1] : (progress?.message || phaseInfo[1]);
  bar.style.width = `${percentages[phase] ?? 24}%`;
  panel.classList.toggle('is-complete', phase === 'complete');
  panel.classList.toggle('is-failed', phase === 'failed');
  if (phase === 'complete' && !environmentRefreshInProgress) {
    environmentRefreshInProgress = true;
    refresh().catch(error).finally(() => { environmentRefreshInProgress = false; });
  }
}

function renderServiceWorkspace() {
  const root = $('#page-integrations');
  if (!root) return;

  const selected = environmentServiceDefinitions.find(item => item.id === environmentSelectedService) || environmentServiceDefinitions[0];
  if (!selected) return;

  const integration = environmentIntegration(selected.id);
  const detected = environmentDetectedService(selected.id);
  const status = environmentStatusLabel(integration, detected, selected);
  const statusClass = environmentStatusClass(status);
  const query = String(environmentConnectorQuery || '').trim().toLowerCase();
  const visibleServices = environmentServiceDefinitions.filter(item =>
    !query || `${item.name} ${item.category} ${item.description}`.toLowerCase().includes(query)
  );
  const rail = visibleServices.map(item => {
    const record = environmentIntegration(item.id);
    const evidence = environmentDetectedService(item.id);
    const itemStatus = environmentStatusLabel(record, evidence, item);
    const dotClass = environmentStatusClass(itemStatus);
    const availability = item.adapter ? 'Connector available' : 'Catalogue entry  |  adapter not installed';
    return `<button type="button" class="env-service-entry ${item.id === selected.id ? 'is-selected' : ''} ${dotClass}" data-env-service="${item.id}" aria-pressed="${item.id === selected.id ? 'true' : 'false'}">
      <span class="env-service-entry-main"><strong>${esc(item.name)}</strong><small>${esc(item.category)}${evidence ? '  |  Detected' : ''}  |  ${esc(availability)}</small></span>
      <span class="env-status-dot env-status-mini ${dotClass}" title="${esc(itemStatus)}" role="img" aria-label="${esc(itemStatus)}"></span>
    </button>`;
  }).join('');

  const repoInput = selected.repo
    ? `<label class="env-service-field"><span>${esc(selected.inputLabel || 'Repository')}</span><input id="env-service-repo" type="text" value="${esc(integration?.config?.repo || '')}" placeholder="${esc(selected.inputPlaceholder || 'owner/repository')}" autocomplete="off"></label>`
    : '';
  const lastChecked = integration?.lastCheckedAt ? fmtDate(integration.lastCheckedAt) : 'Not checked yet';
  let resultMessage = integration?.lastMessage || (integration?.enabled ? 'Configured; a verification check is required.' : (detected ? `Detected in project evidence: ${detected.evidence}.` : 'Not connected to this project.'));
  if (!selected.adapter) resultMessage = 'This provider is listed in the catalogue, but its executable adapter and authentication flow are not installed. It is not represented as a working connection.';
  const actions = selected.adapter
    ? `<div class="env-service-actions"><button type="button" class="env-button" data-env-service-save="${selected.id}">${integration?.enabled ? 'Update connection' : 'Add connection'}</button><button type="button" class="env-button env-button-primary" data-env-service-check="${selected.id}" ${integration?.enabled ? '' : 'disabled'}>Check connection</button></div>`
    : `<div class="env-service-unavailable"><strong>Adapter not installed</strong><p>This catalogue entry becomes connectable when its provider adapter and secure authentication flow are available.</p></div>`;
  const detection = detected
    ? `<div class="env-service-section"><span class="env-service-label">PROJECT EVIDENCE</span><p>${esc(detected.evidence)}  |  ${esc(detected.category)}</p></div>`
    : '';

  root.innerHTML = `
    <div class="env-connections">
      <header class="env-connections-header"><div><span class="env-eyebrow">ENVIRONMENT / CONNECTIONS</span><h1>Connections</h1><p>Services detected in this project, verified connections, and the wider connector catalogue.</p></div><button type="button" class="env-button" data-env-check-all>Check all connections</button></header>
      <div class="env-service-workspace">
        <nav class="env-service-rail" aria-label="Connector catalogue">
          <span class="env-rail-label">CONNECTOR CATALOGUE  |  ${environmentServiceDefinitions.length}</span>
          <label class="env-connector-search"><span>Find a service</span><input id="env-connector-search" type="search" value="${esc(environmentConnectorQuery)}" placeholder="Search services" autocomplete="off"></label>
          <div class="env-service-list">${rail || '<div class="empty-state">No services match this search.</div>'}</div>
          <div class="env-service-legend">
  <span><i class="env-status-dot is-good"></i> Verified</span>
  <span><i class="env-status-dot is-bad"></i> Check failed</span>
  <span><i class="env-status-dot is-detected"></i> Detected in project</span>
  <span><i class="env-status-dot is-neutral"></i> Not connected</span>
  <span><i class="env-status-dot is-warn"></i> Not ready</span>
</div>
        </nav>
        <section class="env-service-detail" aria-live="polite">
          <div class="env-service-detail-top"><div><span class="env-eyebrow">${esc(selected.category)}${selected.adapter ? '  |  CONNECTOR AVAILABLE' : '  |  CATALOGUE'}</span><h2>${esc(selected.name)}</h2><p>${esc(selected.description)}</p></div><span class="env-status-dot ${statusClass}" title="${esc(status)}" role="img" aria-label="${esc(status)}"></span></div>
          ${detection}
          <div class="env-service-section"><span class="env-service-label">REQUIREMENTS</span><p>${esc(selected.requirement)}</p></div>
          <div class="env-service-section"><span class="env-service-label">ACCESS SCOPE</span><p>${esc(selected.scope)}</p></div>
          ${repoInput}
          <div class="env-service-result"><span class="env-service-label">LATEST INSPECTION</span><p>${esc(resultMessage)}</p><small>Last checked: ${esc(lastChecked)}</small></div>
          ${actions}
        </section>
      </div>
      <footer class="env-connections-footer">Green means verified. Red means a connection check failed. Amber means the connector or its configuration is not ready. Grey means the service is not connected. Detection never implies authentication.</footer>
    </div>`;
}async function loadIntegrations() {
  if (!dashboard) {
    try { dashboard = await call('Dashboard'); }
    catch (err) { error(err); return; }
  }
  renderServiceWorkspace();
}

async function saveEnvironmentService(provider) {
  const definition = environmentServiceDefinitions.find(item => item.id === provider);
  if (!definition || !definition.adapter) return;
  const repo = definition.repo ? ($('#env-service-repo')?.value || '').trim() : '';
  if (definition.repo && !/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repo)) {
    toast(`Enter a valid ${definition.name} project path.`);
    return;
  }
  try {
    await call('AddIntegration', provider, repo);
    dashboard = await call('Dashboard');
    renderServiceWorkspace();
    toast(`${definition.name} connection added. Run Check connection to verify it.`);
  } catch (err) {
    error(err);
  }
}async function checkEnvironmentService(provider) {
  const definition = environmentServiceDefinitions.find(item => item.id === provider);
  if (!definition || !definition.adapter) return;
  try {
    const result = await call('CheckIntegration', provider);
    dashboard = await call('Dashboard');
    renderServiceWorkspace();
    const message = result?.message || `${definition.name} check completed.`;
    toast(message);
  } catch (err) {
    const resultNode = $('#page-integrations .env-service-result p');
    if (resultNode) resultNode.textContent = err?.message || String(err);
    error(err);
  }
}
async function checkAllEnvironmentServices(button) {
  if (!dashboard?.project?.id) {
    toast('Open a project before checking connections.');
    return;
  }

  const originalLabel = button?.textContent?.trim() || 'Check all connections';

  if (button) {
    button.disabled = true;
    button.textContent = 'Checking...';
  }

  try {
    const results = await call('CheckIntegrations');

    dashboard = await call('Dashboard');
    renderServiceWorkspace();

    const checked = Array.isArray(results) ? results : [];
    const successful = checked.filter(result =>
      ['ok', 'healthy', 'connected', 'success'].includes(
        String(result?.status || '').toLowerCase()
      )
    ).length;

    const failed = checked.length - successful;

    if (checked.length === 0) {
      toast('No enabled connections are configured.');
    } else if (failed > 0) {
      toast(`${failed} of ${checked.length} connection checks need attention.`);
    } else {
      toast(`${successful} connection checks passed.`);
    }
  } catch (err) {
    error(err);
  } finally {
    const currentButton = $('[data-env-check-all]');

    if (currentButton) {
      currentButton.disabled = false;
      currentButton.textContent = originalLabel;
    }
  }
}

/* ENVOS_PROJECT_MENU_POSITIONING_V1 */
function setEnvironmentProjectMenuOpen(open, trigger = null) {
  const menu = $('[data-env-project-menu]');

  document.querySelectorAll('[data-env-project-picker]').forEach(button => {
    button.setAttribute('aria-expanded', String(Boolean(open)));
  });

  if (!menu) return;

  menu.hidden = !open;

  if (!open || !trigger) return;

  const viewportPadding = 12;
  const triggerRect = trigger.getBoundingClientRect();
  const menuRect = menu.getBoundingClientRect();

  const menuWidth =
    menuRect.width || Math.min(440, window.innerWidth - viewportPadding * 2);

  const menuHeight =
    menuRect.height || Math.min(360, window.innerHeight - viewportPadding * 2);

  const maxLeft = Math.max(
    viewportPadding,
    window.innerWidth - menuWidth - viewportPadding
  );

  const left = Math.min(
    Math.max(viewportPadding, triggerRect.left),
    maxLeft
  );

  let top = triggerRect.bottom + 8;

  if (top + menuHeight > window.innerHeight - viewportPadding) {
    top = Math.max(
      viewportPadding,
      triggerRect.top - menuHeight - 8
    );
  }

  menu.style.setProperty('left', `${Math.round(left)}px`, 'important');
  menu.style.setProperty('right', 'auto', 'important');
  menu.style.setProperty('top', `${Math.round(top)}px`, 'important');
}
function installEnvironmentWorkspaceInteractions() {
  document.addEventListener('click', async event => {
    if (
      !event.target.closest('[data-env-project-control]') &&
      !event.target.closest('[data-env-project-picker]') &&
      !event.target.closest('[data-env-project-menu]')
    ) {
      setEnvironmentProjectMenuOpen(false);
    }

    const pickerButton = event.target.closest('[data-env-project-picker]');

    if (pickerButton) {
      const menu = $('[data-env-project-menu]');

      if (menu) {
        setEnvironmentProjectMenuOpen(menu.hidden, pickerButton);
      }

      return;
    }

    const projectChoice = event.target.closest('[data-env-select-project]');

    if (projectChoice) {
      const projectId = projectChoice.dataset.envSelectProject;
      setEnvironmentProjectMenuOpen(false);

      if (!projectId || projectId === currentProjectId) return;

      try {
        await call('SelectProject', projectId);
        await refresh();
        toast('Project switched.');
      } catch (err) {
        error(err);
      }

      return;
    }

    const openProjectAction = event.target.closest(
      '[data-env-action="open-project"]'
    );

    if (openProjectAction) {
      setEnvironmentProjectMenuOpen(false);
    }

    const node = event.target.closest('[data-env-node]');
    if (node) {
      environmentSelectedNode = node.dataset.envNode;
      renderEnvironmentMap(dashboard, projectProfile);
      renderEnvironmentInspector(dashboard, projectProfile);
      return;
    }

    const service = event.target.closest('[data-env-service]');
    if (service) {
      environmentSelectedService = service.dataset.envService;
      renderServiceWorkspace();
      return;
    }

    const saveService = event.target.closest('[data-env-service-save]');
    if (saveService) {
      await saveEnvironmentService(saveService.dataset.envServiceSave);
      return;
    }

    const checkService = event.target.closest('[data-env-service-check]');
    if (checkService && !checkService.disabled) {
      await checkEnvironmentService(checkService.dataset.envServiceCheck);
      return;
    }

    const checkAllButton = event.target.closest('[data-env-check-all]');
    if (checkAllButton && !checkAllButton.disabled) {
      await checkAllEnvironmentServices(checkAllButton);
      return;
    }
    const pageButton = event.target.closest('[data-env-page]');
    if (pageButton) {
      page(pageButton.dataset.envPage);
      return;
    }

    const action = event.target.closest('[data-env-action]');
    if (!action) return;
    if (action.dataset.envAction === 'open-project') {
      if (typeof openProject === 'function') await openProject();
    } else if (action.dataset.envAction === 'scan') {
      $('#rescan')?.click();
    }
  });

  document.addEventListener('keydown', event => {
    if (event.key !== 'Escape') return;
    setEnvironmentProjectMenuOpen(false);
  });
  document.addEventListener('input', event => {
    if (!event.target.matches('#env-connector-search')) return;
    environmentConnectorQuery = event.target.value || '';
    const value = environmentConnectorQuery;
    renderServiceWorkspace();
    const nextSearch = $('#env-connector-search');
    if (nextSearch) {
      nextSearch.focus();
      nextSearch.setSelectionRange(value.length, value.length);
    }
  });

  try {
    EventsOn('environmentos:reconcile', renderEnvironmentProgress);
  } catch (err) {
    console.warn('Environment OS reconciliation events are not available yet.', err);
  }
}

installEnvironmentWorkspaceInteractions();

async function refresh() {
  try {
    let listedProjects = [];
    try {
      const response = await call('ListProjects');
      listedProjects = Array.isArray(response) ? response : [];
    } catch (listError) {
      console.warn('Project listing failed; attempting to recover the active project.', listError);
    }
    knownProjects = listedProjects;

    let selectedId = '';
    try { selectedId = await call('CurrentProject') || ''; }
    catch (currentError) { console.warn('Current project lookup failed.', currentError); }

    if (!selectedId && knownProjects.length && knownProjects[0]?.id) {
      selectedId = knownProjects[0].id;
      await call('SelectProject', selectedId);
    }

    dashboard = await call('Dashboard');
    const dashboardProject = dashboard?.project || null;
    if (dashboardProject?.id) {
      selectedId = dashboardProject.id;
      if (!knownProjects.some(project => project.id === dashboardProject.id)) {
        knownProjects.unshift(dashboardProject);
      }
    } else if (!selectedId && knownProjects.length && knownProjects[0]?.id) {
      selectedId = knownProjects[0].id;
      await call('SelectProject', selectedId);
      dashboard = await call('Dashboard');
    }

    currentProjectId = dashboard?.project?.id || selectedId || '';
    const sidebarProject = $('#sidebar-project-context');
    if (sidebarProject) {
      const sidebarProjectData =
        dashboardProject ||
        knownProjects.find(item => item.id === currentProjectId) ||
        null;

      sidebarProject.textContent =
        sidebarProjectData?.name || 'No project selected';

      sidebarProject.title =
        sidebarProjectData?.rootPath || 'No project selected';

      const sidebarProjectButton =
        sidebarProject.closest('[data-env-project-picker]');

      if (sidebarProjectButton) {
        const projectName =
          sidebarProjectData?.name || 'No project selected';

        sidebarProjectButton.title =
          sidebarProjectData?.rootPath || projectName;

        sidebarProjectButton.setAttribute(
          'aria-label',
          `Switch project. Current project: ${projectName}`
        );
      }
    }
    projectProfile = null;
    if (currentProjectId) {
      try { projectProfile = await call('ProjectProfile'); }
      catch (profileError) { console.warn('Project profile is unavailable; using the project placeholder.', profileError); }
    }

    renderDashboard(dashboard);
    $('#engine-status').textContent = 'Ready';
  } catch (err) {
    $('#engine-status').textContent = 'Offline';
    error(err);
  }
}async function openProject(){try{const p=await call('OpenProject');if(p?.id){await refresh();toast('Project registered and indexed.')} }catch(e){error(e)}}
 async function search(query,target){if(!query.trim())return;try{const hits=await call('Search',query);target.innerHTML=hits.length?hits.map(x=>`<div class="result-card"><strong>${esc(x.path)}</strong><small>${esc(x.language)}  |  lines ${x.lineStart}-${x.lineEnd}  |  score ${x.score.toFixed(1)}</small><pre>${esc(x.snippet)}</pre></div>`).join(''):'<div class="empty-state">No indexed evidence matched. Try a broader query or reconcile the index.</div>'}catch(e){error(e)}}
 async function loadStructure(){try{const [symbols,edges]=await Promise.all([call('Symbols'),call('Edges')]);$('#symbol-count').textContent=symbols.length;$('#edge-count').textContent=edges.length;$('#symbol-list').innerHTML=symbols.slice(0,80).map(s=>`<div class="compact-row"><span>${esc(s.name)} <small> |  ${esc(s.kind)}</small></span><small>${esc(s.filePath)}:${s.lineStart}  |  ${s.confidence}</small></div>`).join('')||'<div class="empty-state">No symbols indexed yet.</div>';$('#edge-list').innerHTML=edges.slice(0,80).map(e=>`<div class="compact-row"><span>${esc(e.sourcePath)}</span><small>-> ${esc(e.targetPath)}  |  ${e.confidence}</small></div>`).join('')||'<div class="empty-state">No local import edges found.</div>'}catch(e){error(e)}}
 async function loadMemories(){try{const items=await call('Memories');$('#memory-list').innerHTML=items.length?items.map(m=>`<article class="memory-card"><span class="tag">${esc(m.kind)}</span><span class="tag">${esc(m.trust)}</span><h3>${esc(m.title)}</h3><p>${esc(m.content)}</p><small class="muted">${esc(m.provenance)}  |  ${esc(fmtDate(m.updatedAt))}</small></article>`).join(''):'<div class="panel empty-state">No engineering memories yet. Record decisions and constraints that should survive a new AI session.</div>'}catch(e){error(e)}}
 async function loadMCP(){try{$('#mcp-config').textContent=await call('MCPConfig')}catch(e){error(e)}}
 async function loadImpact(){try{const v=await call('Impact');renderImpact(v,$('#impact-output'))}catch(e){$('#impact-output').textContent='No project selected.'}}
 function renderImpact(v,target){target.innerHTML=`<div class="panel-head"><div><div class="eyebrow">WORKING TREE</div><h3>${esc(v.git.branch)}  |  ${esc(String(v.git.revision).slice(0,8))}</h3></div><span class="pill ${v.git.dirty?'':'pill-green'}">${v.git.dirty?'MODIFIED':'CLEAN'}</span></div><div class="findings">${(v.findings||[]).map(x=>`<div class="finding warn">${esc(x)}</div>`).join('')}</div><div class="two-col"><div><div class="eyebrow">CHANGED PATHS</div>${(v.changedFiles||[]).map(x=>`<div class="compact-row"><span>${esc(x)}</span><small>modified</small></div>`).join('')||'<div class="empty-state">No changed paths.</div>'}</div><div><div class="eyebrow">LIKELY TESTS</div>${(v.suggestedTests||[]).map(x=>`<div class="compact-row"><span>${esc(x)}</span><small>candidate</small></div>`).join('')||'<div class="empty-state">No matching tests discovered.</div>'}</div></div><div class="eyebrow" style="margin-top:20px">RECORDED DEPENDANTS</div>${(v.dependants||[]).map(x=>`<div class="compact-row"><span>${esc(x.sourcePath)}</span><small>imports ${esc(x.targetPath)}  |  inferred</small></div>`).join('')||'<div class="empty-state">No importers recorded for changed paths.</div>'}<small class="muted">This is a heuristic review aid, not a proof of safety. No tests or scripts were run.</small>`}
 async function loadTimeline(){try{const items=await call('Timeline');$('#timeline-list').innerHTML=items.length?items.map(v=>`<div class="timeline-row"><strong>${esc(v.title)}</strong><p>${esc(v.type)}  |  ${esc(v.trust)}${v.revision?'  |  '+esc(String(v.revision).slice(0,8)):''}</p><small>${esc(fmtDate(v.occurredAt))}</small></div>`).join(''):'<div class="empty-state">No recorded events yet.</div>'}catch(e){error(e)}}
 async function replay(){const rev=$('#replay-revision').value.trim();if(!rev)return;try{const v=await call('Replay',rev);$('#replay-output').innerHTML=`<div class="replay-result"><h3>${esc(v.subject)}</h3><p class="muted">${esc(v.revision)}  |  ${esc(fmtDate(v.commitTime))}</p><div class="eyebrow">CHANGED FILES</div>${(v.changedFiles||[]).map(x=>`<div class="compact-row"><span>${esc(x)}</span></div>`).join('')||'<div class="empty-state">No changed paths recorded.</div>'}<div class="eyebrow" style="margin-top:13px">HISTORICAL SOURCE SAMPLE</div>${(v.files||[]).map(x=>`<div class="result-card"><strong>${esc(x.path)}</strong><small>${esc(x.contentHash.slice(0,12))}  |  ${x.sizeBytes} bytes</small><pre>${esc(x.content)}</pre></div>`).join('')||'<div class="empty-state">No eligible text files were available in this revision.</div>'}<div class="eyebrow" style="margin-top:13px">REPLAY LIMITATIONS</div>${v.limitations.map(x=>`<div class="finding warn">${esc(x)}</div>`).join('')}</div>`;toast('Historical context reconstructed.')}catch(e){error(e)}}
 async function compile(){const q=$('#agent-query').value.trim();if(!q)return;try{const v=await call('BuildContext',q);$('#context-output').innerHTML=`<div class="eyebrow">${esc(v.project.name)}  |  ${esc(v.branch)}  |  ${esc(String(v.revision).slice(0,8))}</div><p class="muted">${v.items.length} source files  |  ${v.memories.length} memories  |  ~${v.approxTokens} tokens</p>${v.warnings.map(x=>`<div class="finding warn">${esc(x)}</div>`).join('')}${v.memories.map(x=>`<div class="result-card"><strong>Memory  |  ${esc(x.title)}</strong><small>${esc(x.kind)}  |  ${esc(x.trust)}</small><p>${esc(x.content)}</p></div>`).join('')}${v.items.map(x=>`<div class="result-card"><strong>${esc(x.path)}</strong><small>lines ${x.lineStart}-${x.lineEnd}  |  ${esc(x.trust)}  |  ${esc(x.hash.slice(0,12))}</small><pre>${esc(x.content)}</pre></div>`).join('')}`;toast('Context package compiled.')}catch(e){error(e)}}
 $('#nav').addEventListener('click',e=>{const b=e.target.closest('[data-page]');if(b)page(b.dataset.page)});

$('#project-switcher').addEventListener('click',async e=>{
 if(e.target.closest('#picker-open')){
  await openProject();
  $('#project-switcher').hidden=true;
  return;
 }

 const choice=e.target.closest('[data-project-id]');
 if(!choice)return;

 try{
  await call('SelectProject',choice.dataset.projectId);
  $('#project-switcher').hidden=true;
  await refresh();
  toast('Project switched.');
 }catch(err){
  error(err);
 }
});

$('#connections-list').addEventListener('click',e=>{
 const connect=e.target.closest('[data-open-provider]');
 if(!connect)return;

 page('integrations');

 const target=document.querySelector(
  `[data-integration="${connect.dataset.openProvider}"]`
 );

 if(target){
  target.focus({preventScroll:true});
  target.scrollIntoView({behavior:'smooth',block:'center'});
 }
});
document.addEventListener('click',e=>{const b=e.target.closest('[data-goto]');if(b)page(b.dataset.goto)});
 $('#open-project').onclick=openProject;$('#hero-open').onclick=openProject;$('#hero-scan').onclick=async()=>{try{await call('ScanNow');await refresh();toast('Project index reconciled.')}catch(e){error(e)}};$('#rescan').onclick=$('#hero-scan').onclick;
 $('#overview-search').onclick=()=>search($('#overview-query').value,$('#overview-results'));$('#overview-query').onkeydown=e=>{if(e.key==='Enter')$('#overview-search').click()};$('#code-search').onclick=()=>search($('#code-query').value,$('#code-results'));$('#code-query').onkeydown=e=>{if(e.key==='Enter')$('#code-search').click()};
 $('#save-memory').onclick=async()=>{const title=$('#memory-title').value.trim(),content=$('#memory-content').value.trim();if(!title||!content){toast('Add a title and content first.');return}try{await call('AddMemory',title,content,$('#memory-kind').value);$('#memory-title').value='';$('#memory-content').value='';await loadMemories();await refresh();toast('Memory saved.')}catch(e){error(e)}};
 $('#copy-mcp').onclick=async()=>{try{await navigator.clipboard.writeText($('#mcp-config').textContent);toast('MCP configuration copied.')}catch(e){toast('Select and copy the configuration manually.')}};$('#compile-context').onclick=compile;
 $$('[data-integration]').forEach(b=>b.onclick=async()=>{const provider=b.dataset.integration;let repo='';if(provider==='github'){repo=$('#github-repo').value.trim();if(!repo){toast('Enter GitHub owner/repository first.');return}}try{await call('AddIntegration',provider,repo);await loadIntegrations();toast(provider+' configured.')}catch(e){error(e)}});
 $('#run-impact').onclick=loadImpact;$('#refresh-timeline').onclick=loadTimeline;$('#run-replay').onclick=replay;
 window.addEventListener('DOMContentLoaded',()=>{});refresh();setInterval(()=>{if(currentPage==='overview')refresh()},30000);
})();
