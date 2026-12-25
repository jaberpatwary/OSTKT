(() => {
  'use strict';

  let userPromise;
  let namesPromise;
  window.serviceDeskDirectory = {
    user() {
      if (!userPromise) {
        userPromise = fetch('/api/auth/me', { cache: 'no-store' })
          .then((response) => response.ok ? response.json() : null)
          .then((data) => data?.user || null)
          .catch(() => null);
      }
      return userPromise;
    },
    assignees() {
      if (!namesPromise) {
        namesPromise = fetch('/api/it-team', { cache: 'no-store' })
          .then((response) => response.ok ? response.json() : { matches: [] })
          .then((data) => [...new Set((data.matches || []).map((item) => String(item.Name || item.name || '').trim()).filter(Boolean))]
            .sort((left, right) => left.localeCompare(right)))
          .catch(() => []);
      }
      return namesPromise;
    },
  };
})();
