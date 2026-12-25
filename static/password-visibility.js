(() => {
  'use strict';

  const style = document.createElement('style');
  style.textContent = `
    .password-control{display:flex;align-items:stretch;gap:8px;width:100%;min-width:0;margin-top:4px}
    .password-control>input{flex:1 1 auto;width:auto!important;min-width:0;margin-top:0!important}
    .password-visibility-toggle{flex:0 0 auto;width:auto;height:48px;min-width:58px;margin:0;border:1px solid #cbd5e1;border-radius:10px;background:#fff;padding:0 10px;color:#334155;font:600 12px Manrope,system-ui,sans-serif;cursor:pointer}
    .password-visibility-toggle:hover{background:#f8fafc}
    .password-visibility-toggle:focus-visible{outline:3px solid #818cf8;outline-offset:2px}
    html.dark .password-visibility-toggle{border-color:#475569;background:#111827;color:#e2e8f0}
    html.dark .password-visibility-toggle:hover{background:#1e293b}
  `;
  document.head.appendChild(style);

  function bindPasswordInputs(root = document) {
    const inputs = root.matches?.('input[type="password"]')
      ? [root]
      : [...(root.querySelectorAll?.('input[type="password"]') || [])];
    for (const input of inputs) {
      if (input.dataset.passwordToggleReady === 'true') continue;
      input.dataset.passwordToggleReady = 'true';
      const wrapper = document.createElement('span');
      wrapper.className = 'password-control';
      input.before(wrapper);
      wrapper.append(input);
      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'password-visibility-toggle';
      button.textContent = 'Show';
      button.setAttribute('aria-label', 'Show password');
      button.setAttribute('aria-pressed', 'false');
      input.form?.addEventListener('reset', () => {
        input.type = 'password';
        button.textContent = 'Show';
        button.setAttribute('aria-label', 'Show password');
        button.setAttribute('aria-pressed', 'false');
      });
      button.addEventListener('click', () => {
        const visible = input.type === 'password';
        input.type = visible ? 'text' : 'password';
        button.textContent = visible ? 'Hide' : 'Show';
        button.setAttribute('aria-label', visible ? 'Hide password' : 'Show password');
        button.setAttribute('aria-pressed', String(visible));
      });
      wrapper.append(button);
    }
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', () => bindPasswordInputs(), { once: true });
  else bindPasswordInputs();
  new MutationObserver((records) => {
    for (const record of records) for (const node of record.addedNodes) {
      if (node.nodeType === Node.ELEMENT_NODE) bindPasswordInputs(node);
    }
  }).observe(document.documentElement, { childList: true, subtree: true });
})();
