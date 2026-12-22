import { EventsOn } from '../wailsjs/runtime/runtime.js';
import './terminal.css';

(() => {
  if (window.__environmentOSTerminalMounted) return;
  window.__environmentOSTerminalMounted = true;

  const api = () => window.go?.main?.App;
  let root;
  let input;
  let output;
  let catalogNode;
  let statusNode;
  let stopButton;
  let activeJobId = '';
  let pendingStart = false;
  let pendingEvents = [];
  let history = [];
  let historyIndex = -1;
  let completions = [];

  const escapeText = value => String(value ?? '');

  function appendOutput(value, kind = 'result') {
    if (!output) return;
    const line = document.createElement('pre');
    line.className = `envos-term-line is-${kind}`;
    line.textContent = escapeText(value);
    output.append(line);
    output.scrollTop = output.scrollHeight;
  }

  function setStatus(value, mode = '') {
    if (!statusNode) return;
    statusNode.textContent = value;
    statusNode.dataset.state = mode;
  }

  function setRunning(running) {
    if (stopButton) stopButton.hidden = !running;
    if (input) input.readOnly = running;
    setStatus(running ? 'RUNNING' : 'READY', running ? 'running' : 'ready');
  }

  function renderCatalog(items) {
    if (!catalogNode) return;
    catalogNode.replaceChildren();
    const heading = document.createElement('div');
    heading.className = 'envos-term-catalog-heading';
    heading.textContent = 'COMMAND INDEX';
    catalogNode.append(heading);
    for (const item of items || []) {
      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'envos-term-catalog-item';
      const name = document.createElement('strong');
      name.textContent = item.name || item.Name || '';
      const description = document.createElement('small');
      description.textContent = item.description || item.Description || '';
      button.append(name, description);
      button.addEventListener('click', () => {
        const usage = item.usage || item.Usage || item.name || item.Name || '';
        input.value = item.name || item.Name || usage.split(/\s+[<[]/)[0];
        input.focus();
      });
      catalogNode.append(button);
    }
  }

  async function loadCatalog() {
    const bridge = api();
    if (!bridge?.CommandCatalog) {
      appendOutput('Desktop command bridge is not ready yet. Close and reopen Command mode.', 'error');
      return;
    }
    try {
      renderCatalog(await bridge.CommandCatalog());
    } catch (error) {
      appendOutput(error?.message || String(error), 'error');
    }
  }

  function mount() {
    if (document.querySelector('.envos-terminal-launcher')) return;

    root = document.createElement('div');
    root.className = 'envos-terminal-overlay';
    root.hidden = true;
    root.innerHTML = `
      <section class="envos-terminal-window" role="dialog" aria-modal="true" aria-labelledby="envos-terminal-title">
        <header class="envos-terminal-topbar">
          <div class="envos-terminal-brand">
            <span class="envos-terminal-glyph">&gt;_</span>
            <span><strong id="envos-terminal-title">Environment OS</strong><small>COMMAND MODE | ROOTOGRAPHY</small></span>
          </div>
          <div class="envos-terminal-top-actions">
            <span class="envos-terminal-status" data-status>READY</span>
            <button type="button" class="envos-terminal-close" data-close aria-label="Close command mode">&#10005;</button>
          </div>
        </header>
        <div class="envos-terminal-body">
          <aside class="envos-terminal-catalog" data-catalog aria-label="Available commands"></aside>
          <main class="envos-terminal-main">
            <div class="envos-terminal-intro">
              <span class="envos-terminal-eyebrow">SHARED COMMAND ENGINE</span>
              <p>Run Environment OS commands against the active project. This is the same command registry used by the standalone CLI.</p>
              <small>Use <kbd>Tab</kbd> for completion | <kbd>Up</kbd>/<kbd>Down</kbd> for session history | <kbd>Ctrl+C</kbd> to stop a running command.</small>
            </div>
            <div class="envos-terminal-output" data-output aria-live="polite">
              <pre class="envos-term-line is-system">Environment OS command workspace ready.</pre>
              <pre class="envos-term-line is-muted">Type help to explore the command registry. Commands are scoped to Environment OS; arbitrary OS shell execution is not enabled.</pre>
            </div>
            <div class="envos-terminal-prompt">
              <span class="envos-terminal-prompt-mark">envos <i>&gt;</i></span>
              <textarea data-input rows="1" spellcheck="false" autocomplete="off" autocapitalize="off" aria-label="Environment OS command" placeholder="rootograph . | search authentication | help"></textarea>
              <button type="button" class="envos-terminal-stop" data-stop hidden>Stop</button>
              <button type="button" class="envos-terminal-run" data-run aria-label="Run command" title="Run command (Enter)"><svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M8 5v14l11-7z"></path></svg><kbd>Enter</kbd></button>
            </div>
            <footer class="envos-terminal-footer"><span>Environment OS | Shared command registry</span><span data-footer-status>LOCAL PROJECT CONTEXT</span></footer>
          </main>
        </div>
      </section>`;
    document.body.append(root);

    const launcher = document.createElement('button');
    launcher.type = 'button';
    launcher.className = 'envos-terminal-launcher';
    launcher.setAttribute('aria-label', 'Open Environment OS command mode');
    launcher.title = 'Command mode (Ctrl+K)';
    launcher.innerHTML = '<span class="envos-terminal-launcher-glyph" aria-hidden="true">&gt;_</span>';

    const sidebar = document.querySelector('.sidebar');
    const sidebarBottom = sidebar?.querySelector('.sidebar-bottom');

    if (sidebar && sidebarBottom) {
      sidebar.insertBefore(launcher, sidebarBottom);
    } else {
      const host = sidebar?.querySelector('.primary-nav') || sidebar || document.querySelector('aside');
      if (host) host.append(launcher);
      else document.body.append(launcher);
    }

    input = root.querySelector('[data-input]');
    output = root.querySelector('[data-output]');
    catalogNode = root.querySelector('[data-catalog]');
    statusNode = root.querySelector('[data-status]');
    stopButton = root.querySelector('[data-stop]');

    launcher.addEventListener('click', open);
    root.querySelector('[data-close]').addEventListener('click', close);
    root.querySelector('[data-run]').addEventListener('click', runCommand);
    stopButton.addEventListener('click', stopCommand);
    root.addEventListener('click', event => { if (event.target === root) close(); });

    input.addEventListener('keydown', async event => {
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        await runCommand();
      } else if (event.key === 'Tab') {
        event.preventDefault();
        await completeCommand();
      } else if (event.key === 'ArrowUp' && input.selectionStart === 0 && input.selectionEnd === 0) {
        if (history.length) {
          event.preventDefault();
          historyIndex = Math.max(0, historyIndex - 1);
          input.value = history[historyIndex] || '';
          input.setSelectionRange(input.value.length, input.value.length);
        }
      } else if (event.key === 'ArrowDown' && input.selectionStart === input.value.length) {
        if (history.length) {
          event.preventDefault();
          historyIndex = Math.min(history.length, historyIndex + 1);
          input.value = historyIndex === history.length ? '' : history[historyIndex];
        }
      } else if (event.key.toLowerCase() === 'c' && event.ctrlKey && activeJobId) {
        event.preventDefault();
        await stopCommand();
      } else if (event.key.toLowerCase() === 'l' && event.ctrlKey) {
        event.preventDefault();
        output.replaceChildren();
      }
    });

    input.addEventListener('input', async () => {
      if (!input.value.trim()) { completions = []; return; }
      // Completion is requested on Tab; avoid a bridge round-trip on every keystroke.
    });

    EventsOn('environmentos:command:output', payload => {
      if (payload?.jobId === activeJobId) appendOutput(payload.chunk, 'result');
      else if (pendingStart) pendingEvents.push({ type: 'output', payload });
    });
    EventsOn('environmentos:command:complete', payload => {
      if (payload?.jobId === activeJobId) finishCommand(payload);
      else if (pendingStart) pendingEvents.push({ type: 'complete', payload });
    });
    EventsOn('environmentos:command:project', payload => {
      const label = root.querySelector('[data-footer-status]');
      if (label && payload?.projectId) label.textContent = `ACTIVE PROJECT | ${payload.projectId.slice(0, 8)}`;
    });
  }

  async function open() {
    root.hidden = false;
    document.body.classList.add('envos-terminal-open');
    await loadCatalog();
    input.focus();
  }

  function close() {
    if (!root) return;
    root.hidden = true;
    document.body.classList.remove('envos-terminal-open');
  }

  async function completeCommand() {
    const bridge = api();
    if (!bridge?.CommandCompletions || activeJobId || pendingStart) return;
    try {
      completions = await bridge.CommandCompletions(input.value);
      if (completions?.length) {
        const first = completions[0];
        const text = first.text || first.Text;
        if (text) {
          const current = input.value;
          const trailing = /\s$/.test(current);
          const words = current.trimEnd().split(/\s+/);
          if (!trailing && words.length) words[words.length - 1] = text;
          else words.push(text);
          input.value = words.join(' ') + ' ';
          input.focus();
          input.setSelectionRange(input.value.length, input.value.length);
          setStatus(`${completions.length} MATCH${completions.length === 1 ? '' : 'ES'}`, 'ready');
        }
      }
    } catch (error) {
      appendOutput(error?.message || String(error), 'error');
    }
  }

  async function runCommand() {
    if (activeJobId || pendingStart) return;
    const line = input.value.trim();
    if (!line) return;
    const bridge = api();
    if (!bridge?.StartCommand) {
      appendOutput('Desktop command bridge is not ready.', 'error');
      return;
    }
    appendOutput(`envos > ${line}`, 'input');
    if (history[history.length - 1] !== line) history.push(line);
    historyIndex = history.length;
    input.value = '';
    pendingStart = true;
    pendingEvents = [];
    setRunning(true);
    try {
      const id = await bridge.StartCommand(line);
      activeJobId = id;
      pendingStart = false;
      const queued = pendingEvents;
      pendingEvents = [];
      for (const item of queued) {
        if (item.payload?.jobId !== activeJobId) continue;
        if (item.type === 'output') appendOutput(item.payload.chunk, 'result');
        else finishCommand(item.payload);
      }
    } catch (error) {
      pendingStart = false;
      pendingEvents = [];
      activeJobId = '';
      setRunning(false);
      appendOutput(error?.message || String(error), 'error');
    }
  }

  async function stopCommand() {
    if (!activeJobId) return;
    const id = activeJobId;
    const bridge = api();
    try { await bridge?.StopCommand?.(id); }
    catch (error) { appendOutput(error?.message || String(error), 'error'); }
  }

  function finishCommand(payload) {
    if (!payload || payload.jobId !== activeJobId) return;
    activeJobId = '';
    setRunning(false);
    const code = Number(payload.exitCode || 0);
    if (code === 0) setStatus('EXIT 0', 'success');
    else if (code === 130) setStatus('STOPPED', 'muted');
    else setStatus(`EXIT ${code}`, 'error');
    input.focus();
  }

  function boot() {
    if (!document.body) return;
    mount();
    document.addEventListener('keydown', event => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        if (root.hidden) open(); else close();
      }
      if (event.key === 'Escape' && !root.hidden) close();
    });
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot, { once: true });
  else boot();
})();