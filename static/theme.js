(() => {
  'use strict';
  const storageKey = 'ost-theme';
  const root = document.documentElement;
  const pageRefreshSelector = '#refreshBtn, #taskAdminRefresh, #dashboardRefresh, #taskRefreshButton, #inventoryRefresh, #refreshAudit, #refreshUsers, #healthRefresh, [data-refresh]';
  document.addEventListener('click', (event) => {
    const origin = event.target instanceof Element ? event.target : event.target?.parentElement;
    const button = origin?.closest(pageRefreshSelector);
    if (!button) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    const refreshURL = new URL(window.location.href);
    refreshURL.searchParams.set('_refresh', String(Date.now()));
    window.location.replace(refreshURL.toString());
  }, true);
  const toggles = [...document.querySelectorAll('[data-theme-toggle]')];
  const isDark = () => root.classList.contains('dark');

  function readPreference(key, fallback) {
    try { return localStorage.getItem(key) || fallback; } catch (_) { return fallback; }
  }
  function writePreference(key, value) {
    try { localStorage.setItem(key, value); } catch (_) { /* Storage may be disabled. */ }
  }
  function applyWorkspacePreferences() {
    const savedAccent = readPreference('ost-accent', 'evergreen');
    const accentAliases = { indigo: 'evergreen', ocean: 'evergreen', violet: 'brass', teal: 'evergreen' };
    const accent = ['evergreen', 'brass', 'slate'].includes(savedAccent) ? savedAccent : (accentAliases[savedAccent] || 'evergreen');
    root.dataset.accent = accent;
    if (accent !== savedAccent) writePreference('ost-accent', accent);
    root.classList.toggle('workspace-density-compact', readPreference('ost-density', 'comfortable') === 'compact');
  }
  applyWorkspacePreferences();

  const nativeFetch = window.fetch.bind(window);
  window.fetch = (resource, options = {}) => {
    const requestURL = new URL(resource instanceof Request ? resource.url : resource, location.href);
    const method = String(options.method || (resource instanceof Request ? resource.method : 'GET')).toUpperCase();
    if (requestURL.origin === location.origin && !['GET', 'HEAD', 'OPTIONS'].includes(method)) {
      const headers = new Headers(resource instanceof Request ? resource.headers : undefined);
      new Headers(options.headers || {}).forEach((value, key) => headers.set(key, value));
      const cookie = document.cookie.split(';').map((part) => part.trim()).find((part) => part.startsWith('ost_csrf='));
      if (cookie) headers.set('X-CSRF-Token', decodeURIComponent(cookie.slice('ost_csrf='.length)));
      options = { ...options, headers };
    }
    return nativeFetch(resource, options);
  };

  function updateToggles() {
    const dark = isDark();
    toggles.forEach((toggle) => {
      toggle.textContent = dark ? '☀️ Light mode' : '🌙 Dark mode';
      toggle.setAttribute('aria-pressed', String(dark));
      toggle.setAttribute('aria-label', dark ? 'Switch to light mode' : 'Switch to dark mode');
    });
  }

  updateToggles();
  toggles.forEach((toggle) => toggle.addEventListener('click', () => {
    root.classList.toggle('dark');
    try { localStorage.setItem(storageKey, isDark() ? 'dark' : 'light'); } catch (_) { /* Storage may be disabled. */ }
    updateToggles();
  }));

  document.querySelectorAll('[data-roles]').forEach((link) => { link.style.display = 'none'; });
  fetch('/api/auth/me').then((response) => response.ok ? response.json() : null).then((data) => {
    if (!data?.user?.role) return;
    document.querySelectorAll('[data-roles]').forEach((link) => {
      const roles = (link.dataset.roles || '').split(',').map((role) => role.trim());
      link.style.display = roles.includes(data.user.role) ? '' : 'none';
    });
    const button = document.createElement('button');
    button.type = 'button'; button.textContent = 'Sign out';
    button.title = 'Signed in as ' + (data.user.display_name || data.user.username);
    button.className = 'workspace-rail-signout';
    button.addEventListener('click', async () => {
      button.disabled = true;
      try { await fetch('/api/auth/logout', { method: 'POST' }); } catch (_) {}
      location.replace('/login');
    });
    mountWorkspaceRail(data.user, button);
  }).catch(() => {});

  function mountWorkspaceRail(user, signOutButton) {
    if (document.getElementById('workspaceRail')) return;
    const path = location.pathname.replace(/\/+$/, '') || '/';
    const dashboardPath = path === '/' || path === '/dashboard';
    const currentView = new URLSearchParams(location.search).get('view') || 'tickets';
    const links = [
      { href: '/?view=tickets', label: 'Tickets', icon: '<path d="M4 5h16v14H4zM8 9h8M8 13h5"/><path d="M7 3v4m10-4v4"/>' },
      { href: '/?view=tasks', label: 'Tasks', icon: '<path d="m5 12 4 4L19 6"/><path d="M4 4h3m10 16h3"/>' },
      { href: '/?view=inventory', label: 'Inventory', icon: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 9h10M7 13h6M7 16h3"/>' },
      { href: '/admin', label: 'Ticket admin', icon: '<path d="M4 5h16v14H4zM8 9h8M8 13h5"/><path d="M7 3v4m10-4v4"/>' },
      { href: '/admin/tasks', label: 'Task admin', icon: '<path d="M8 6h12M8 12h12M8 18h12M4 6h.01M4 12h.01M4 18h.01"/>' },
      { href: '/workspace', label: 'Operations', icon: '<path d="M3 20h18M5 20V8l7-5 7 5v12M9 20v-7h6v7"/>' },
      { href: '/admin/users', label: 'Users & roles', roles: ['admin'], icon: '<circle cx="9" cy="8" r="3"/><path d="M3 20a6 6 0 0 1 12 0m2-9h4m-2-2v4"/>' },
      { href: '/admin/audit', label: 'Audit history', roles: ['admin', 'manager'], icon: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5m4-1v5l3 2"/>' },
      { href: '/admin/password-log', label: 'Password changes', roles: ['admin'], icon: '<circle cx="8" cy="15" r="4"/><path d="m11 12 8-8 2 2-2 2 2 2-3 3-2-2-3 3"/>' },
      { href: '/admin/health', label: 'System health', roles: ['admin', 'manager'], icon: '<path d="M3 12h4l2-6 4 12 2-6h6"/><path d="M4 4h16v16H4z"/>' },
      { href: '/account/security', label: 'Account security', roles: ['admin', 'manager'], icon: '<path d="M12 3 5 6v5c0 4.6 2.9 8.2 7 10 4.1-1.8 7-5.4 7-10V6z"/><path d="m9 12 2 2 4-4"/>' },
      { href: '/account/security', label: 'Account security', roles: ['agent'], icon: '<path d="M12 3 5 6v5c0 4.6 2.9 8.2 7 10 4.1-1.8 7-5.4 7-10V6z"/><path d="m9 12 2 2 4-4"/>' }
    ];
    const rail = document.createElement('aside');
    rail.id = 'workspaceRail';
    rail.className = 'workspace-rail';
    rail.setAttribute('aria-label', 'Service Desk navigation');
    rail.innerHTML = '<a class="workspace-rail-brand" href="/dashboard"><span class="workspace-brand-glyph" aria-hidden="true">SD</span><span><strong>Service Desk</strong><small>IT operations</small></span></a><button id="workspaceRailMenu" class="workspace-rail-menu-button" type="button" aria-controls="workspaceRailMenuItems" aria-expanded="false">Menu</button><div class="workspace-rail-section">WORKSPACE</div><nav id="workspaceRailMenuItems" class="workspace-rail-nav" aria-label="Workspace pages"></nav><div class="workspace-rail-spacer"></div><section class="workspace-rail-preferences" aria-label="Display preferences"><div class="workspace-rail-section">APPEARANCE</div><button id="workspaceTheme" class="workspace-density-button workspace-theme-button" type="button"></button><label class="workspace-preference-row"><span>Accent color</span><select id="workspaceAccent" aria-label="Accent color"><option value="evergreen">Evergreen</option><option value="brass">Brass</option><option value="slate">Slate</option></select></label><button id="workspaceDensity" class="workspace-density-button" type="button"></button><div class="workspace-user-chip"><span class="workspace-user-avatar" aria-hidden="true"></span><span class="workspace-user-copy"><strong></strong><small></small></span></div></section>';
    const navList = rail.querySelector('.workspace-rail-nav');
    const menuButton = rail.querySelector('#workspaceRailMenu');
    const setMenuOpen = (open) => {
      rail.classList.toggle('is-menu-open', open);
      menuButton.setAttribute('aria-expanded', String(open));
      menuButton.setAttribute('aria-label', open ? 'Close navigation menu' : 'Open navigation menu');
      menuButton.textContent = open ? 'Close menu' : 'Menu';
    };
    links.forEach((item) => {
      if (item.roles && !item.roles.includes(user.role)) return;
      const link = document.createElement('a');
      link.href = item.href;
      link.className = 'workspace-rail-link';
      link.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true">' + item.icon + '</svg><span></span>';
      link.querySelector('span').textContent = item.label;
      const active = item.href === '/?view=tickets'
        ? dashboardPath && !['tasks', 'inventory'].includes(currentView)
        : item.href === '/?view=tasks'
          ? dashboardPath && currentView === 'tasks'
          : item.href === '/?view=inventory'
            ? (dashboardPath && currentView === 'inventory') || path === '/inventory' || path === '/admin/inventory'
            : path === item.href;
      if (active) { link.classList.add('is-active'); link.setAttribute('aria-current', 'page'); }
      link.addEventListener('click', () => {
        setMenuOpen(false);
      });
      navList.append(link);
    });
    document.body.prepend(rail);
    document.body.classList.add('workspace-app-shell');
    menuButton.addEventListener('click', () => {
      setMenuOpen(!rail.classList.contains('is-menu-open'));
    });
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && rail.classList.contains('is-menu-open')) {
        setMenuOpen(false);
        menuButton.focus();
      }
    });
    const compactNavigation = window.matchMedia('(max-width: 1440px)');
    compactNavigation.addEventListener?.('change', (event) => {
      if (!event.matches) setMenuOpen(false);
    });

    const accent = rail.querySelector('#workspaceAccent');
    accent.value = root.dataset.accent;
    accent.addEventListener('change', () => {
      root.dataset.accent = accent.value;
      writePreference('ost-accent', accent.value);
    });
    const themeButton = rail.querySelector('#workspaceTheme');
    const refreshThemeLabel = () => {
      themeButton.textContent = isDark() ? '☀ Light' : '☾ Dark';
      themeButton.setAttribute('aria-label', isDark() ? 'Switch to light mode' : 'Switch to dark mode');
      themeButton.setAttribute('aria-pressed', String(isDark()));
    };
    refreshThemeLabel();
    themeButton.addEventListener('click', () => {
      root.classList.toggle('dark');
      writePreference(storageKey, isDark() ? 'dark' : 'light');
      updateToggles();
      refreshThemeLabel();
    });
    const density = rail.querySelector('#workspaceDensity');
    const refreshDensityLabel = () => {
      const compact = root.classList.contains('workspace-density-compact');
      density.textContent = compact ? 'Comfortable' : 'Compact';
      density.setAttribute('aria-label', compact ? 'Use comfortable spacing' : 'Use compact spacing');
      density.setAttribute('aria-pressed', String(compact));
    };
    refreshDensityLabel();
    density.addEventListener('click', () => {
      const compact = !root.classList.contains('workspace-density-compact');
      root.classList.toggle('workspace-density-compact', compact);
      writePreference('ost-density', compact ? 'compact' : 'comfortable');
      refreshDensityLabel();
    });
    const displayName = user.display_name || user.username || 'Service Desk user';
    rail.querySelector('.workspace-user-copy strong').textContent = displayName;
    rail.querySelector('.workspace-user-copy small').textContent = (user.role || 'user').replaceAll('_', ' ');
    rail.querySelector('.workspace-user-avatar').textContent = displayName.trim().split(/\s+/).slice(0, 2).map((part) => part[0] || '').join('').toUpperCase();
    rail.querySelector('.workspace-rail-preferences').append(signOutButton);
  }
})();
