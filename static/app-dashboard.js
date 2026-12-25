(() => {
    'use strict';

    // ---------- DOM ----------
    const $ = (id) => document.getElementById(id);
    const assistantPanelPlaceholder = document.createComment('assistant panel home');
    const el = {
      homeScreen: $('homeScreen'), resultScreen: $('resultScreen'),
      workspaceTabs: $('workspaceTabs'), ticketModeButton: $('ticketModeButton'), taskModeButton: $('taskModeButton'), inventoryModeButton: $('inventoryModeButton'),
      workspaceLayout: $('workspaceLayout'), taskWorkspace: $('taskWorkspace'), inventoryWorkspace: $('inventoryWorkspace'), taskForm: $('taskForm'),
      taskDescriptionInput: $('taskDescriptionInput'), taskCreatedByInput: $('taskCreatedByInput'), taskAssigneeInput: $('taskAssigneeInput'), taskAssigneeSuggestions: $('taskAssigneeSuggestions'), taskSubmitButton: $('taskSubmitButton'),
      taskAssistantDock: $('taskAssistantDock'), assistantDemo: $('assistantDemo'), assistantPanel: $('assistantPanel'), assistantTitle: $('ticketAssistantTitle'),
      ticketAssistantOpenButton: $('ticketAssistantOpenButton'),
      assistantDemoFlow: $('assistantDemoFlow'), assistantDemoMessage: $('assistantDemoMessage'), assistantDemoUse: $('assistantDemoUse'),
      assistantSubtitle: $('ticketAssistantTitle').parentElement.querySelector('p'),
      taskFormTitle: $('taskFormTitle'), taskCancelEditButton: $('taskCancelEditButton'), taskFormError: $('taskFormError'),
      taskCreatorCustomWrap: $('taskCreatorCustomWrap'), taskCreatorCustomInput: $('taskCreatorCustomInput'),
      taskSearchInput: $('taskSearchInput'), taskClearSearchButton: $('taskClearSearchButton'), taskAnalyticsRange: $('taskAnalyticsRange'), taskRefreshButton: $('taskRefreshButton'),
      taskAssistantOpenButton: $('taskAssistantOpenButton'), taskCreateOpenButton: $('taskCreateOpenButton'),
      taskList: $('taskList'), taskListSummary: $('taskListSummary'), taskEmptyState: $('taskEmptyState'), taskLoadError: $('taskLoadError'),
      taskTotalCount: $('taskTotalCount'), taskPendingCount: $('taskPendingCount'), taskInProgressCount: $('taskInProgressCount'), taskDoneCount: $('taskDoneCount'), taskTodayCount: $('taskTodayCount'),
      taskAnalyticsHint: $('taskAnalyticsHint'), taskStatusChart: $('taskStatusChart'), taskOwnerChart: $('taskOwnerChart'), taskTrendChart: $('taskTrendChart'),
      dashboardSection: $('dashboardSection'), ticketSection: $('ticketSection'),
      combinedPendingTicketCount: $('combinedPendingTicketCount'), combinedPendingTaskCount: $('combinedPendingTaskCount'),
      combinedPendingTaskList: $('combinedPendingTaskList'), combinedPendingTaskEmpty: $('combinedPendingTaskEmpty'),
      myAssignedWorkCaption: $('myAssignedWorkCaption'), myAssignedWorkCount: $('myAssignedWorkCount'),
      myAssignedWorkList: $('myAssignedWorkList'), myAssignedWorkEmpty: $('myAssignedWorkEmpty'),
      nameInput: $('nameInput'), clearBtn: $('clearBtn'), suggestions: $('suggestions'), hint: $('hint'),
      employeeCard: $('employeeCard'), cardName: $('cardName'), cardEmpId: $('cardEmpId'), cardDept: $('cardDept'),
      cardEmail: $('cardEmail'), cardPhone: $('cardPhone'),
      ticketDetails: $('ticketDetails'), problemInput: $('problemInput'), assignedToInput: $('assignedToInput'),
      assignedToSuggestions: $('assignedToSuggestions'),
      assetTagInput: $('assetTagInput'), employeeAssetOptions: $('employeeAssetOptions'), assetTagHint: $('assetTagHint'),
      ticketKnowledgeSuggestions: $('ticketKnowledgeSuggestions'), ticketKnowledgeList: $('ticketKnowledgeList'),
      actionButtons: $('actionButtons'), doneBtn: $('doneBtn'), pendingBtn: $('pendingBtn'), doneSub: $('doneSub'),
      pendingPanel: $('pendingPanel'), pendingCount: $('pendingCount'), pendingList: $('pendingList'),
      assistantInput: $('assistantInput'), assistantStatus: $('assistantStatus'),
      assistantMic: $('assistantMic'), assistantSpeakToggle: $('assistantSpeakToggle'), assistantExpand: $('assistantExpand'),
      assistantVoiceNote: $('assistantVoiceNote'),
      assistantExamples: $('assistantExamples'), assistantExamplesToggle: $('assistantExamplesToggle'),
      assistantMicDevice: $('assistantMicDevice'), assistantMicRefresh: $('assistantMicRefresh'), assistantVoiceLanguage: $('assistantVoiceLanguage'),
      assistantMessages: $('assistantMessages'), assistantSend: $('assistantSend'), assistantPreviewNotice: $('assistantPreviewNotice'),
      assistantConnectionBadge: $('assistantConnectionBadge'),
      assistantEmployeeOptions: $('assistantEmployeeOptions'), assistantAssigneeOptions: $('assistantAssigneeOptions'),
      assistantSelectedPerson: $('assistantSelectedPerson'), assistantSelectedPersonLabel: $('assistantSelectedPersonLabel'),
      assistantClearPerson: $('assistantClearPerson'),
      dashTotal: $('dashTotal'), dashPending: $('dashPending'), dashDone: $('dashDone'), dashToday: $('dashToday'),
      dashboardRecent: $('dashboardRecent'), dashboardEmpty: $('dashboardEmpty'),
      dashboardCompletionRate: $('dashCompletionRate'), dashboardProgress: $('dashboardProgress'),
      donutDone: $('donutDone'), donutPending: $('donutPending'), donutDoneLabel: $('donutDoneLabel'),
      donutPendingLabel: $('donutPendingLabel'), donutTotalLabel: $('donutTotalLabel'), issueTypeChart: $('issueTypeChart'),
      categoryChart: $('categoryChart'), monthlyChart: $('monthlyChart'),
      analyticsRange: $('analyticsRange'), analyticsRangeHint: $('analyticsRangeHint'), dashboardSearch: $('dashboardSearch'),
      assigneeWorkload: $('assigneeWorkload'), dashUnassigned: $('dashUnassigned'), dashOldest: $('dashOldest'),
      recentTicketCount: $('recentTicketCount'), clearTicketFilters: $('clearTicketFilters'),
      dashboardUpdated: $('dashboardUpdated'), dashboardRefresh: $('dashboardRefresh'), dashboardError: $('dashboardError'), dashboardRetryButton: $('dashboardRetryButton'),
      resultHeader: $('resultHeader'), resultIcon: $('resultIcon'), resultTitle: $('resultTitle'), resultSubtitle: $('resultSubtitle'),
      ticketNumber: $('ticketNumber'), rName: $('rName'), rEmpId: $('rEmpId'), rDept: $('rDept'), rProblem: $('rProblem'), rAsset: $('rAsset'), rAssignee: $('rAssignee'), rCreator: $('rCreator'), rEmail: $('rEmail'),
      rStatus: $('rStatus'), rCreated: $('rCreated'), pendingNote: $('pendingNote'),
      printBtn: $('printBtn'), convertDoneBtn: $('convertDoneBtn'), newTicketBtn: $('newTicketBtn'),
      toastBox: $('toastBox'), toastText: $('toastText'), toastIcon: $('toastIcon'),
    };
    const taskLayout = document.createElement('div');
    taskLayout.className = 'task-workspace-layout';
    const taskDashboard = document.createElement('section');
    taskDashboard.className = 'task-dashboard-section';
    taskDashboard.setAttribute('aria-label', 'Task operations dashboard');
    const taskEntry = document.createElement('section');
    taskEntry.className = 'task-entry-section';
    taskEntry.setAttribute('aria-labelledby', 'taskEntryTitle');
    const taskEntryHeader = document.createElement('header');
    taskEntryHeader.className = 'task-entry-header';
    const taskEntryLogo = document.createElement('span');
    taskEntryLogo.className = 'task-entry-logo';
    taskEntryLogo.setAttribute('aria-hidden', 'true');
    taskEntryLogo.textContent = '✓';
    const taskEntryTitle = document.createElement('h2');
    taskEntryTitle.id = 'taskEntryTitle';
    taskEntryTitle.textContent = 'Task Management';
    const taskEntryDescription = document.createElement('p');
    taskEntryDescription.textContent = 'Create and assign team work';
    taskEntryHeader.append(taskEntryLogo, taskEntryTitle, taskEntryDescription);
    const taskPageHeader = el.taskWorkspace.querySelector(':scope > .task-page-header');
    const taskSummary = el.taskWorkspace.querySelector(':scope > .task-summary-grid');
    const taskAnalytics = el.taskWorkspace.querySelector(':scope > .task-analytics');
    const taskListCard = el.taskList.closest('.task-list-card');
    taskDashboard.append(taskPageHeader, taskSummary, taskAnalytics, taskListCard);
    taskEntry.append(taskEntryHeader, el.taskForm, el.taskAssistantDock);
    taskLayout.append(taskDashboard, taskEntry);
    el.taskWorkspace.replaceChildren(taskLayout);
    const assistantPromptDefaults = [...document.querySelectorAll('[data-assistant-prompt]')].map((button) => ({ prompt: button.dataset.assistantPrompt, label: button.textContent }));
    const assistantMicControls = el.assistantMic.parentElement;
    assistantMicControls.before(el.assistantEmployeeOptions, el.assistantAssigneeOptions, el.assistantSelectedPerson);
    const browserSpeechRecognitionAvailable = Boolean(window.SpeechRecognition || window.webkitSpeechRecognition);
    el.assistantMic.disabled = !browserSpeechRecognitionAvailable && (!navigator.mediaDevices?.getUserMedia || !window.MediaRecorder || !window.AudioContext);
    if (el.assistantMic.disabled) el.assistantMic.title = 'Microphone recording is not supported in this browser';
    const assistantComposerRow = el.assistantInput.parentElement;
    const oldAssistantVoiceToolbar = el.assistantMic.parentElement;
    assistantComposerRow.insertBefore(el.assistantMic, el.assistantSend);
    assistantComposerRow.insertBefore(el.assistantSpeakToggle, el.assistantSend);
    el.assistantMic.className = 'assistant-icon-button flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-slate-200 bg-white text-lg text-slate-600 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50';
    el.assistantSpeakToggle.className = 'assistant-icon-button flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-blue-600 text-lg text-white shadow-md shadow-blue-700/25 hover:bg-blue-700';
    el.assistantMic.textContent = '🎙️';
    el.assistantSpeakToggle.textContent = '◖)))';
    oldAssistantVoiceToolbar.classList.add('hidden');

    document.title = 'Auto Ticket System · Operations Dashboard';

    const DEBOUNCE_MS = 200;
    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    const state = {
      selected: null,     // Selected employee.
      matches: [],        // Current suggestions.
      activeIndex: -1,    // Keyboard-highlighted suggestion.
      searchSeq: 0,       // Ignore stale search responses.
      busy: false,
      ticket: null,       // Ticket shown on the result screen.
      pollToken: 0,       // Cancel email status polling.
    };
    let assetLookupSequence = 0;
    let debounceTimer = null;
    let dashboardTickets = [];
    let taskEntries = [];
    let signedInCreatorName = '';
    let signedInUsername = '';
    let editingTaskId = null;
    let taskSearchTimer = null;
    let activeIssueFilter = '';
    const assistantConversation = [];
    let assistantVoiceReplies = false;
    let assistantVoiceMode = false;
    let assistantMediaStream = null;
    let assistantMediaRecorder = null;
    let assistantAudioContext = null;
    let assistantAudioFrame = 0;
    let assistantVoiceCancelled = false;
    let assistantManualStop = false;
    let assistantSpeechRecognition = null;
    let assistantEnabled = false;
    let assistantAIEnabled = false;
    let assistantBrowserVoiceFallback = false;
    let assistantTaskMode = false;
    let assistantRequestActive = false;
    let assistantSelectedEmployeeID = '';
    let assistantSelectedEmployeeName = '';
    let assistantConversationEmployeeID = '';
    let assistantSearchSequence = 0;
    let assistantSearchTimer = null;
    let assistantSuggestionIndex = 0;
    let ticketAssigneeMatches = [];
    let ticketAssigneeActiveIndex = -1;
    let taskAssigneeMatches = [];
    let taskAssigneeActiveIndex = -1;
    let assistantAssignees = [];
    let taskAssignees = [];
    let taskAssigneeOptions = ['Unassigned'];
    let currentUserRole = '';

    // ---------- Helpers ----------
    const show = (node) => node.classList.remove('hidden');
    const hide = (node) => node.classList.add('hidden');
    const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
    const toEnglishDigits = (value) => String(value);

    let dateFmt;
    try {
      dateFmt = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit', timeZone: 'Asia/Dhaka' });
    } catch (_) {
      dateFmt = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit' });
    }
    const formatDate = (iso) => { const d = new Date(iso); return isNaN(d) ? '—' : dateFmt.format(d); };

    async function api(path, options = {}) {
      const opts = { ...options };
      if (opts.body) opts.headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
      const res = await fetch(path, { cache: 'no-store', ...opts });
      let data = {};
      try { data = await res.json(); } catch (_) { /* Response is not JSON. */ }
      return { ok: res.ok, status: res.status, data };
    }

    async function apiAllPages(path, key) {
      const results = [];
      let total = Infinity;
      for (let offset = 0; offset < total; offset += 10000) {
        const url = new URL(path, window.location.origin);
        url.searchParams.set('limit', '10000');
        url.searchParams.set('offset', String(offset));
        const result = await api(url.pathname + url.search);
        if (!result.ok) return result;
        const page = Array.isArray(result.data[key]) ? result.data[key] : [];
        total = Number(result.data.total ?? page.length);
        results.push(...page);
        if (page.length === 0 || results.length >= total) break;
      }
      return { ok: true, data: { [key]: results, total } };
    }

    const teamDirectoryReady = Promise.all([
      window.serviceDeskDirectory?.user?.() || Promise.resolve(null),
      window.serviceDeskDirectory?.assignees?.() || Promise.resolve([]),
    ]).then(([user, names]) => {
      currentUserRole = String(user?.role || '').toLowerCase();
      assistantAssignees = Array.isArray(names) ? names : [];
      taskAssignees = [...assistantAssignees];
      taskAssigneeOptions = ['Unassigned', ...taskAssignees];
      if (el.taskAssigneeInput) el.taskAssigneeInput.value = '';
      if (document.activeElement === el.taskAssigneeInput) renderTaskAssigneeSuggestions();
    });

    async function loadCurrentUser() {
      try {
        const { ok, data } = await api('/api/auth/me');
        const user = ok && data.user ? data.user : null;
        signedInCreatorName = String(user?.display_name || user?.username || '').trim();
        signedInUsername = String(user?.username || '').trim();
        if (!signedInCreatorName) throw new Error('Signed-in account name unavailable');
        setTaskCreatorValue(signedInCreatorName);
        el.taskCreatedByInput.disabled = true;
        $('taskCreatorHint').textContent = `Signed in as ${signedInCreatorName}`;
      } catch (_) {
        $('taskCreatorHint').textContent = 'Could not identify signed-in account';
      }
    }

    let ticketKnowledgeTimer = 0;
    let ticketKnowledgeSequence = 0;
    async function updateTicketKnowledgeSuggestions() {
      const query = el.problemInput.value.trim();
      const sequence = ++ticketKnowledgeSequence;
      if (query.length < 4) {
        el.ticketKnowledgeList.replaceChildren();
        el.ticketKnowledgeSuggestions.classList.add('hidden');
        return;
      }
      try {
        const { ok, data } = await api('/api/platform/knowledge?q=' + encodeURIComponent(query));
        if (sequence !== ticketKnowledgeSequence) return;
        const articles = ok && Array.isArray(data.articles) ? data.articles.slice(0, 3) : [];
        el.ticketKnowledgeList.replaceChildren(...articles.map((article) => {
          const card = document.createElement('details');
          card.className = 'rounded-lg border border-teal-100 bg-white/80 px-3 py-2';
          const title = document.createElement('summary');
          title.className = 'cursor-pointer text-sm font-semibold text-slate-700';
          title.textContent = article.title || 'Support guide';
          const body = document.createElement('p');
          body.className = 'mt-2 whitespace-pre-wrap text-xs leading-5 text-slate-600';
          body.textContent = article.body || '';
          card.append(title, body);
          return card;
        }));
        el.ticketKnowledgeSuggestions.classList.toggle('hidden', articles.length === 0);
      } catch (_) {
        if (sequence === ticketKnowledgeSequence) el.ticketKnowledgeSuggestions.classList.add('hidden');
      }
    }

    function appendAssistantMessage(role, content) {
      const row = document.createElement('div');
      row.className = `flex ${role === 'user' ? 'justify-end' : 'justify-start'}`;
      const bubble = document.createElement('p');
      bubble.className = role === 'user'
        ? 'max-w-[92%] whitespace-pre-wrap rounded-2xl rounded-tr-md bg-blue-600 px-3 py-2.5 text-sm leading-relaxed text-white shadow-sm'
        : 'max-w-[92%] whitespace-pre-wrap rounded-2xl rounded-tl-md border border-slate-200 bg-white px-3 py-2.5 text-sm leading-relaxed text-slate-700 shadow-sm';
      bubble.textContent = content;
      row.append(bubble);
      el.assistantMessages.append(row);
      el.assistantMessages.scrollTop = el.assistantMessages.scrollHeight;
      return row;
    }

    function appendAssistantTicket(ticket) {
      const card = document.createElement('article');
      card.className = 'ml-auto max-w-[95%] rounded-2xl border border-emerald-200 bg-emerald-50 p-3 text-xs';
      const title = document.createElement('p'); title.className = 'font-bold text-emerald-800'; title.textContent = `Ticket ${ticket.ticket_number} · Pending`;
      const name = document.createElement('p'); name.className = 'mt-1 text-slate-700'; name.textContent = `Employee: ${ticket.employee?.Name || '—'} (${ticket.employee?.EmployeeID || '—'})`;
      const problem = document.createElement('p'); problem.className = 'mt-1 text-slate-600'; problem.textContent = `Problem: ${ticket.problem || '—'}`;
      const assignee = document.createElement('p'); assignee.className = 'mt-1 text-slate-600'; assignee.textContent = `Assignee: ${ticket.assigned_to || 'Unassigned'}`;
      const open = document.createElement('button'); open.type = 'button'; open.className = 'mt-2 rounded-lg border border-emerald-300 bg-white px-3 py-1.5 font-semibold text-emerald-800 hover:bg-emerald-100'; open.textContent = 'View full ticket';
      open.addEventListener('click', () => showResult(ticket));
      const creator = document.createElement('p'); creator.className = 'mt-1 text-slate-600'; creator.textContent = 'Created by: ' + (ticket.created_by || 'Not recorded');
      card.append(title, name, problem, assignee, creator, open);
      el.assistantMessages.append(card);
      el.assistantMessages.scrollTop = el.assistantMessages.scrollHeight;
    }

    function appendAssistantTask(task) {
      const display = taskDisplayFields(task);
      const card = document.createElement('article');
      card.className = 'ml-auto max-w-[95%] rounded-2xl border border-violet-200 bg-violet-50 p-3 text-xs';
      const reference = document.createElement('p'); reference.className = 'font-bold text-violet-800'; reference.textContent = 'Task TSK-' + String(task.id).padStart(6, '0');
      const details = document.createElement('p'); details.className = 'mt-1 text-slate-600'; details.textContent = display.description || '';
      const creator = document.createElement('p'); creator.className = 'mt-1 text-slate-600'; creator.textContent = 'Given by: ' + (display.createdBy || '—');
      const owner = document.createElement('p'); owner.className = 'mt-1 text-slate-600'; owner.textContent = 'Assigned to: ' + (task.assigned_to || 'Unassigned');
      card.append(reference, details, creator, owner);
      el.assistantMessages.append(card);
      el.assistantMessages.scrollTop = el.assistantMessages.scrollHeight;
    }

    function appendAssistantCandidates(matches) {
      if (!Array.isArray(matches) || !matches.length) return;
      const group = document.createElement('div'); group.className = 'flex flex-wrap gap-2';
      matches.forEach((match) => {
        const button = document.createElement('button'); button.type = 'button';
        button.className = 'rounded-xl border border-cyan-200 bg-white px-3 py-2 text-left text-xs shadow-sm hover:bg-cyan-50';
        button.textContent = `${match.name} · ${match.employee_id}${match.department ? ` · ${match.department}` : ''}`;
        button.addEventListener('click', () => {
          const employee = { name: match.name, employee_id: match.employee_id };
          const span = assistantPromptNameCandidates(el.assistantInput.value)[0];
          if (span) insertAssistantEmployeeName(employee, span);
          else {
            el.assistantInput.value = `${el.assistantInput.value.trim()} ${match.name}`.trim();
            if (assistantTaskMode) clearAssistantEmployee(); else rememberAssistantEmployee(employee);
          }
          hide(group);
          el.assistantInput.focus();
          updateAssistantSuggestions();
        });
        group.append(button);
      });
      el.assistantMessages.append(group);
      el.assistantMessages.scrollTop = el.assistantMessages.scrollHeight;
    }

    function setAssistantEmployee(employee) {
      assistantSelectedEmployeeID = employee.EmployeeID || employee.employee_id || '';
      assistantSelectedEmployeeName = employee.Name || employee.name || '';
      el.assistantSelectedPersonLabel.textContent = `Employee: ${assistantSelectedEmployeeName} · ID ${assistantSelectedEmployeeID}`;
      el.assistantSelectedPerson.classList.remove('hidden');
      el.assistantSelectedPerson.classList.add('flex');
      hide(el.assistantEmployeeOptions);
    }

    function clearAssistantEmployee() {
      assistantSelectedEmployeeID = '';
      assistantSelectedEmployeeName = '';
      el.assistantSelectedPerson.classList.add('hidden');
      el.assistantSelectedPerson.classList.remove('flex');
    }

    function rememberAssistantEmployee(employee) {
      assistantSelectedEmployeeID = employee.EmployeeID || employee.employee_id || '';
      assistantSelectedEmployeeName = employee.Name || employee.name || '';
      el.assistantSelectedPerson.classList.add('hidden');
      el.assistantSelectedPerson.classList.remove('flex');
    }

    function revealAssistantOptions(node) {
      const wasHidden = node.classList.contains('hidden');
      node.classList.remove('hidden');
      if (wasHidden) requestAnimationFrame(() => node.scrollIntoView({ block: 'nearest', behavior: 'smooth' }));
    }

    function setAssistantSuggestionActive(container, index = 0) {
      const options = [...container.querySelectorAll('button[role="option"]')];
      if (!options.length) { assistantSuggestionIndex = 0; return; }
      assistantSuggestionIndex = (index + options.length) % options.length;
      options.forEach((option, i) => {
        const active = i === assistantSuggestionIndex;
        option.setAttribute('aria-selected', String(active));
        option.classList.toggle('bg-violet-50', active && container === el.assistantAssigneeOptions);
        option.classList.toggle('text-violet-900', active && container === el.assistantAssigneeOptions);
        option.classList.toggle('bg-cyan-50', active && container === el.assistantEmployeeOptions);
        option.classList.toggle('text-cyan-900', active && container === el.assistantEmployeeOptions);
      });
      options[assistantSuggestionIndex].scrollIntoView({ block: 'nearest' });
    }

    function assistantEmployeeNameSpan(text) {
      const prefix = /^(?:(?:please|create|make|open|submit|new|i need|i want)\s+)*(?:a\s+)?(?:ticket\s+)?(?:for\s+)?/i.exec(text);
      let start = prefix ? prefix[0].length : 0;
      // Also support problem-first messages such as "PC issue for Tajdin".
      const cue = /\b(?:for|employee|user|requester|person|name|given by|created by|requested by|from)\s+/ig;
      let cueMatch;
      while ((cueMatch = cue.exec(text))) start = cueMatch.index + cueMatch[0].length;
      if (start === 0 && /^(?:my\s+)?(?:pc|computer|laptop|network|printer|internet|email|password|login|wifi|keyboard|monitor|mouse)\b/i.test(text)) {
        const issueEnd = /\b(?:problem|issue|not working|broken|is down|doesn.t work)\b/i.exec(text);
        if (issueEnd) start = issueEnd.index + issueEnd[0].length;
      }
      const rest = text.slice(start);
      const markers = [/\s+(?:er|ar|r|for)\s+/i, /\b(?:problem|issue|pc|computer|laptop|network|printer|internet|email|password|login|broken|wifi|keyboard|monitor|mouse|software|hardware|somossa|assign(?:ed|ee)?|assing)\b/i, /['’]s\b/i, /[,.!?;:]/];
      let end = rest.length;
      markers.forEach((marker) => { const found = marker.exec(rest); if (found && found.index < end) end = found.index; });
      const raw = rest.slice(0, end).trim();
      const left = rest.slice(0, end).search(/\S|$/);
      const query = raw.replace(/\b(?:bhaiya|bhai|vaiya|vai|apu|apa|sir|madam|mr|ms|is|not|working|down|doesnt|doesn.t|pc|computer|laptop|network|printer|internet|email|password|login|wifi|issue|problem|broken)\b/gi, '').replace(/\bmd\.?\b/gi, '').replace(/\s+/g, ' ').trim();
      return { query, start: start + left, end: start + left + raw.length };
    }

    function assistantEmployeeQuery(text) { return assistantEmployeeNameSpan(text).query; }

    function assistantPromptNameCandidates(text) {
      const cursor = el.assistantInput.selectionStart ?? text.length;
      const before = text.slice(0, cursor);
      const after = text.slice(cursor);
      const tail = /([\p{L}\p{N}@.+-]+(?:\s+[\p{L}\p{N}@.+-]+){0,3})\s*$/u.exec(before);
      if (!tail) return [];
      const phraseStart = before.length - tail[0].length;
      const words = [...tail[1].matchAll(/[\p{L}\p{N}@.+-]+/gu)];
      const candidates = [];
      for (let count = Math.min(4, words.length); count > 0; count--) {
        const first = words[words.length - count];
        const last = words[words.length - 1];
        const start = phraseStart + first.index;
        const end = cursor + after.search(/\S|$/);
        const query = text.slice(start, cursor).trim();
        if (query.length >= 1) candidates.push({ query, start, end: Math.max(cursor, end) });
      }
      return candidates;
    }

    function insertAssistantEmployeeName(employee, spanOverride = null) {
      const text = el.assistantInput.value;
      const span = spanOverride || assistantPromptNameCandidates(text)[0] || assistantEmployeeNameSpan(text);
      const name = employee.Name || employee.name || '';
      if (!name) return false;
      el.assistantInput.value = text.slice(0, span.start) + name + text.slice(span.end);
      if (assistantTaskMode) clearAssistantEmployee();
      else rememberAssistantEmployee(employee);
      el.assistantInput.focus();
      const cursor = span.start + name.length;
      el.assistantInput.setSelectionRange(cursor, cursor);
      hide(el.assistantEmployeeOptions);
      hide(el.assistantAssigneeOptions);
      return true;
    }

    function insertAssistantAssigneeName(name, spanOverride = null) {
      const text = el.assistantInput.value;
      const match = /\b(?:assign(?:ed|ee)?|assing)\b(?:\s+(?:to|by))?\s*(.*)$/i.exec(text);
      if (match) {
        const directive = /^(?:assign(?:ed|ee)?|assing)\b(?:\s+(?:to|by))?\s*/i.exec(match[0])[0];
        el.assistantInput.value = text.slice(0, match.index) + directive + name + text.slice(match.index + match[0].length);
      } else {
        const span = spanOverride || assistantPromptNameCandidates(text)[0];
        if (!span) return false;
        el.assistantInput.value = text.slice(0, span.start) + `Assign to ${name}` + text.slice(span.end);
      }
      el.assistantInput.focus();
      el.assistantInput.setSelectionRange(el.assistantInput.value.length, el.assistantInput.value.length);
      hide(el.assistantAssigneeOptions);
      hide(el.assistantEmployeeOptions);
      return true;
    }

    function taskCreatorSuggestionState(text) {
      const marker = /^\s*(?:given\s*by|requested\s*by|task\s*creator)\s*[:=]?\s*/i.exec(text);
      const start = marker ? marker[0].length : (text.length - text.trimStart().length);
      const remaining = text.slice(start);
      const typed = [...remaining.matchAll(/[\p{L}\p{N}.]+/gu)];
      if (!typed.length) return null;
      const typedTokens = typed.map((match) => match[0].toLocaleLowerCase().replace(/\./g, ''));
      const matches = assistantAssignees.filter((name) => {
        const tokens = name.toLocaleLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim().split(/\s+/);
        for (let offset = 0; offset <= tokens.length - typedTokens.length; offset++) {
          if (typedTokens.every((token, index) => token && tokens[offset + index].startsWith(token))) return true;
        }
        return false;
      });
      if (!matches.length) return null;
      const last = typed[typed.length - 1];
      return { start, end: start + last.index + last[0].length, query: typedTokens.join(' '), matches };
    }

    function insertAssistantTaskCreatorName(name) {
      const state = taskCreatorSuggestionState(el.assistantInput.value);
      if (!state) return false;
      const text = el.assistantInput.value;
      el.assistantInput.value = text.slice(0, state.start) + name + text.slice(state.end);
      el.assistantInput.focus();
      hide(el.assistantAssigneeOptions);
      const cursor = state.start + name.length;
      el.assistantInput.setSelectionRange(cursor, cursor);
      return true;
    }

    function normalizeAssistantNamePart(value) {
      return String(value || '').toLocaleLowerCase().normalize('NFKD').replace(/[\u0300-\u036f]/g, '').replace(/[^\p{L}\p{N}]+/gu, '');
    }

    function assistantNamePartDistance(left, right) {
      const previous = Array.from({ length: right.length + 1 }, (_, index) => index);
      for (let row = 1; row <= left.length; row++) {
        let diagonal = previous[0];
        previous[0] = row;
        for (let column = 1; column <= right.length; column++) {
          const above = previous[column];
          previous[column] = Math.min(previous[column] + 1, previous[column - 1] + 1, diagonal + (left[row - 1] === right[column - 1] ? 0 : 1));
          diagonal = above;
        }
      }
      return previous[right.length];
    }

    function assistantAssigneeMatches(name, query) {
      const aliases = {
        'Towhedul Islam': ['towhid', 'tawhid', 'towhidul', 'tawhidul'],
        'Muhammad Fokhrul Hasan': ['fakhrul', 'fokhrul', 'fukrul', 'fukrun'],
        'Md. Imam Hossan Chowdhury': ['hossain', 'hasan'],
        'Md. Fahad Hossen': ['fahad', 'hossain'],
        'Mabubul Alam Patwary': ['mahbubul', 'mahabubul', 'patwari', 'jaber'],
      };
      const queryParts = String(query || '').split(/\s+/).map(normalizeAssistantNamePart).filter(Boolean);
      if (!queryParts.length) return true;
      const nameParts = String(name || '').split(/\s+/).map(normalizeAssistantNamePart).filter(Boolean);
      const aliasParts = (aliases[name] || []).map(normalizeAssistantNamePart);
      return queryParts.every((part) => {
        const candidates = [...nameParts, ...aliasParts];
        return candidates.some((candidate) => {
          if (candidate.includes(part) || part.includes(candidate)) return true;
          const limit = part.length >= 6 ? 2 : part.length >= 4 ? 1 : 0;
          return limit > 0 && Math.abs(candidate.length - part.length) <= limit && assistantNamePartDistance(part, candidate) <= limit;
        });
      });
    }

    function renderAssistantAssignees(query, purpose = 'assignee', suggestedNames = null, spanOverride = null) {
      const q = String(query || '').toLocaleLowerCase();
      const availableNames = assistantAssignees;
      const matches = suggestedNames || availableNames.filter((name) => assistantAssigneeMatches(name, q));
      el.assistantAssigneeOptions.replaceChildren(...matches.map((name, index) => {
        const option = document.createElement('button');
        option.type = 'button';
        option.setAttribute('role', 'option');
        option.setAttribute('aria-selected', String(index === 0));
        option.className = 'assistant-suggestion-chip assistant-assignee-chip';
        option.textContent = (purpose === 'creator' ? 'Add name' : 'Assign to') + ' · ' + name;
        option.addEventListener('click', () => {
          if (purpose === 'creator' && insertAssistantTaskCreatorName(name)) return;
          insertAssistantAssigneeName(name, spanOverride);
        });
        return option;
      }));
      if (matches.length) revealAssistantOptions(el.assistantAssigneeOptions);
      else hide(el.assistantAssigneeOptions);
    }

    async function updateAssistantSuggestions() {
      await teamDirectoryReady;
      const sequence = ++assistantSearchSequence;
      clearTimeout(assistantSearchTimer);
      const text = el.assistantInput.value;
      if (assistantSelectedEmployeeName && !text.toLocaleLowerCase().includes(assistantSelectedEmployeeName.toLocaleLowerCase())) {
        assistantSelectedEmployeeID = '';
        assistantSelectedEmployeeName = '';
        assistantConversationEmployeeID = '';
      }
      const assigneeMatch = text.match(/\b(?:assign(?:ed|ee)?|assing)\b(?:\s+(?:to|by))?\s*(.*)$/i);
      if (assigneeMatch) {
        renderAssistantAssignees(assigneeMatch[1].trim(), 'assignee');
        hide(el.assistantEmployeeOptions);
        return;
      }
      if (assistantTaskMode) {
        const creatorState = taskCreatorSuggestionState(text);
        if (creatorState) {
          renderAssistantAssignees(creatorState.query, 'creator', creatorState.matches);
          hide(el.assistantEmployeeOptions);
          return;
        }
      }

      const nameCandidates = assistantPromptNameCandidates(text);
      if (!nameCandidates.length) {
        hide(el.assistantEmployeeOptions);
        hide(el.assistantAssigneeOptions);
        return;
      }

      const firstPersonSpan = assistantEmployeeNameSpan(text);
      const enteringFirstPersonName = Boolean(firstPersonSpan.query)
        && !text.slice(firstPersonSpan.end).trim()
        && nameCandidates.some((candidate) => candidate.start >= firstPersonSpan.start && candidate.start < firstPersonSpan.end);
      const matchedAssignee = enteringFirstPersonName ? null : nameCandidates
        .map((candidate) => ({
          ...candidate,
          matches: [...new Set(assistantAssignees
            .filter((name) => assistantAssigneeMatches(name, candidate.query)))],
        }))
        .find((candidate) => candidate.query.length >= 2 && candidate.matches.length);
      if (matchedAssignee) renderAssistantAssignees(matchedAssignee.query, 'assignee', matchedAssignee.matches, matchedAssignee);
      else hide(el.assistantAssigneeOptions);

      const employeeCandidates = nameCandidates.filter((candidate) => candidate.query.length >= 2);
      if (!employeeCandidates.length) {
        hide(el.assistantEmployeeOptions);
        return;
      }
      assistantSearchTimer = setTimeout(async () => {
        try {
          const results = await Promise.all(employeeCandidates.map(async (candidate) => ({
            candidate,
            ...(await api('/api/search?q=' + encodeURIComponent(candidate.query))),
          })));
          if (sequence !== assistantSearchSequence) return;
          const found = results.find((result) => result.ok && Array.isArray(result.data.matches) && result.data.matches.length);
          const matches = found?.data.matches || [];
          const employeeSpan = found?.candidate;
          if (!matches.length || !employeeSpan) {
            hide(el.assistantEmployeeOptions);
            return;
          }
          el.assistantEmployeeOptions.replaceChildren(...matches.map((employee, index) => {
            const option = document.createElement('button');
            option.type = 'button';
            option.setAttribute('role', 'option');
            option.setAttribute('aria-selected', String(index === 0));
            option.className = 'assistant-suggestion-chip assistant-employee-chip';
            option.textContent = 'Employee · ' + (employee.Name || '') + ' · ' + (employee.EmployeeID || '—');
            option.addEventListener('click', () => insertAssistantEmployeeName(employee, employeeSpan));
            return option;
          }));
          revealAssistantOptions(el.assistantEmployeeOptions);
        } catch (_) {
          if (sequence === assistantSearchSequence) hide(el.assistantEmployeeOptions);
        }
      }, 180);
    }
    async function loadAssistantStatus() {
      try {
        const { ok, data } = await api('/api/assistant/status');
        assistantEnabled = ok && data.enabled === true;
        assistantAIEnabled = ok && data.ai_enabled === true;
        assistantBrowserVoiceFallback = !assistantAIEnabled;
      } catch (_) {
        assistantEnabled = false;
        assistantAIEnabled = false;
        assistantBrowserVoiceFallback = false;
      }
      await refreshAssistantMicDevices();
      el.assistantSend.disabled = !assistantEnabled;
      el.assistantMic.disabled = !assistantEnabled || (!assistantAIEnabled && !browserSpeechRecognitionAvailable) || (assistantAIEnabled && (!navigator.mediaDevices?.getUserMedia || !window.MediaRecorder || !window.AudioContext));
        el.assistantVoiceNote.textContent = assistantAIEnabled
        ? 'Voice is transcribed by the configured AI service. Choose a microphone and language below.'
        : browserSpeechRecognitionAvailable
          ? 'Chrome speech service uses your Windows default microphone; Auto uses Bengali. Choose English for English speech.'
          : 'Voice input is unavailable here. Text chat still works; connect an AI speech service to enable voice.';
        el.assistantSend.className = assistantEnabled
        ? 'assistant-icon-button flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-cyan-700 text-lg font-bold text-white hover:bg-cyan-800 disabled:cursor-wait disabled:opacity-60'
        : 'assistant-icon-button flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-slate-300 text-lg font-bold text-white';
      el.assistantStatus.textContent = assistantEnabled
        ? assistantAIEnabled
          ? (assistantTaskMode ? 'AI chat ready · create tasks by text or voice.' : 'AI chat ready · create pending tickets by text or voice.')
          : (browserSpeechRecognitionAvailable
            ? 'Built-in chat ready · voice uses Chrome speech service and the Windows default microphone.'
            : 'Built-in text chat ready · connect an AI speech service to use voice.')
        : 'Chat service is unavailable. Check the app connection and refresh.';
      el.assistantConnectionBadge.textContent = assistantEnabled ? (assistantAIEnabled ? 'AI + chat' : 'Local chat') : 'Unavailable';
      el.assistantConnectionBadge.className = assistantEnabled
        ? 'shrink-0 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[10px] font-bold text-emerald-700'
        : 'shrink-0 rounded-full border border-amber-200 bg-amber-50 px-2.5 py-1 text-[10px] font-bold text-amber-700';
      el.assistantPreviewNotice.textContent = assistantAIEnabled
        ? ''
        : browserSpeechRecognitionAvailable
          ? 'Text chat uses the built-in parser when AI is unavailable. Voice uses Chrome speech service and your Windows default microphone.'
          : 'Text chat uses the built-in parser when AI is unavailable. Voice needs the AI speech service; text chat still works.';
      el.assistantPreviewNotice.classList.toggle('hidden', !assistantEnabled || assistantAIEnabled);
      el.assistantSend.textContent = '↑';
    }

    async function sendAssistantMessage(messageText, selectedAssignee = '', display = null) {
      if (!assistantEnabled || el.assistantSend.disabled) return;
      const taskMode = assistantTaskMode;
      const content = String(messageText || el.assistantInput.value).trim();
      if (!content || content.length > 1200) return;
      assistantRequestActive = true;
      if (display?.conversationMessage) {
        display.conversationMessage.content = content;
        if (display.bubble) display.bubble.textContent = content;
      } else {
        assistantConversation.push({ role: 'user', content });
        appendAssistantMessage('user', content);
      }
      if (assistantConversation.length > 12) assistantConversation.splice(0, assistantConversation.length - 12);
      el.assistantInput.value = '';
      const selectedEmployeeID = taskMode ? '' : assistantSelectedEmployeeID;
      const selectedEmployeeName = assistantSelectedEmployeeName;
      if (selectedEmployeeID && selectedEmployeeName) {
        assistantConversationEmployeeID = selectedEmployeeID;
      }
      if (assistantConversation.length > 12) assistantConversation.splice(0, assistantConversation.length - 12);
      el.assistantSend.disabled = true;
      el.assistantSend.textContent = '…';
      el.assistantStatus.textContent = 'Checking the employee and problem details…';
      try {
        let result;
        for (let attempt = 0; attempt < 2; attempt++) {
          result = await api(taskMode ? '/api/assistant/tasks' : '/api/assistant', {
            method: 'POST',
            body: JSON.stringify({ messages: assistantConversation, selected_employee_id: selectedEmployeeID || assistantConversationEmployeeID, selected_assignee: selectedAssignee }),
          });
          if (result.ok || result.status !== 502 || attempt > 0) break;
          el.assistantStatus.textContent = 'AI is temporarily busy; retrying once…';
          await sleep(700);
        }
        const { ok, status, data } = result;
        if (!ok) throw new Error(data.error || `Chat request failed (${status})`);
        const reply = data.reply || 'Send another message if you need anything else.';
        clearAssistantEmployee();
        appendAssistantMessage('assistant', reply);
        if (assistantVoiceMode) await speakAssistantReply(reply);
        else if (assistantVoiceReplies) speakAssistantReply(reply);
        if (data.created && data.task && taskMode) {
          window.dispatchEvent(new Event('work-notifications:refresh'));
          assistantVoiceMode = false;
          el.assistantMic.textContent = '🎙️';
          appendAssistantTask(data.task);
          assistantConversation.length = 0;
          assistantConversation.push({ role: 'assistant', content: 'Hello! Describe the task in your own words. Your signed-in account is recorded as Given by; an omitted assignee stays unassigned.' });
          assistantConversationEmployeeID = '';
          loadTaskBoard();
          el.assistantStatus.textContent = 'Task created · keep chatting to add another task.';
        } else if (data.created && data.ticket && !taskMode) {
          window.dispatchEvent(new Event('work-notifications:refresh'));
          assistantVoiceMode = false;
          el.assistantMic.textContent = '🎙️';
          appendAssistantTicket(data.ticket);
          assistantConversation.length = 0;
          assistantConversation.push({ role: 'assistant', content: 'Hello! Tell me the employee name and issue, then mention who to assign it to.' });
          assistantConversationEmployeeID = '';
          loadPending();
          loadDashboard();
          el.assistantStatus.textContent = 'Ticket created · Keep typing to create another ticket.';
        } else {
          assistantConversation.push({ role: 'assistant', content: reply });
          appendAssistantCandidates(data.matches);
          if (data.needs_assignee) {
            renderAssistantAssignees('');
            el.assistantStatus.textContent = 'Choose an active team member as the assignee.';
          } else {
            el.assistantStatus.textContent = 'Confirm the employee name and problem.';
          }
        }
      } catch (error) {
        if (!el.assistantInput.value.trim()) el.assistantInput.value = content;
        updateAssistantSuggestions();
        if (assistantVoiceMode) await speakAssistantReply(error.message || 'The chat service encountered a problem. Please try again.');
        appendAssistantMessage('assistant', error.message || 'Could not connect to the chat service.');
        el.assistantStatus.textContent = 'Try again or check the API configuration.';
      } finally {
        assistantRequestActive = false;
        el.assistantSend.textContent = '↑';
        el.assistantSend.disabled = !assistantEnabled;
      }
    }

    function speakAssistantReply(text) {
      if (!('speechSynthesis' in window)) {
        if (assistantVoiceMode) setTimeout(startAssistantAudioInput, 300);
        return Promise.resolve();
      }
      window.speechSynthesis.cancel();
      return new Promise((resolve) => {
        const utterance = new SpeechSynthesisUtterance(text);
        utterance.lang = 'bn-BD';
        const voice = window.speechSynthesis.getVoices().find((item) => /^bn([_-]|$)/i.test(item.lang));
        if (voice) utterance.voice = voice;
        const finishSpeech = () => {
          resolve();
          if (assistantVoiceMode) setTimeout(startAssistantAudioInput, 300);
        };
        utterance.onend = finishSpeech;
        utterance.onerror = finishSpeech;
        window.speechSynthesis.speak(utterance);
      });
    }

    function stopAssistantAudioInput() {
      assistantVoiceCancelled = true;
      assistantManualStop = false;
      if (assistantSpeechRecognition) {
        const recognition = assistantSpeechRecognition;
        assistantSpeechRecognition = null;
        try { recognition.abort(); } catch (_) {}
      }
      if (assistantAudioFrame) cancelAnimationFrame(assistantAudioFrame);
      assistantAudioFrame = 0;
      if (assistantMediaRecorder?.state === 'recording') assistantMediaRecorder.stop();
      assistantMediaStream?.getTracks().forEach((track) => track.stop());
      if (assistantAudioContext && assistantAudioContext.state !== 'closed') assistantAudioContext.close().catch(() => {});
      assistantMediaStream = null;
      assistantMediaRecorder = null;
      assistantAudioContext = null;
    }

    async function refreshAssistantMicDevices() {
      if ((!assistantAIEnabled || assistantBrowserVoiceFallback) && browserSpeechRecognitionAvailable) {
        el.assistantMicDevice.replaceChildren(new Option('Chrome default microphone', ''));
        el.assistantMicDevice.disabled = true;
        el.assistantMicDevice.title = 'Chrome speech recognition uses the default microphone selected in Windows';
        return 1;
      }
      if (!navigator.mediaDevices?.enumerateDevices) return 0;
      try {
        const previous = el.assistantMicDevice.value;
        const inputs = (await navigator.mediaDevices.enumerateDevices()).filter((device) => device.kind === 'audioinput');
        const options = [new Option(inputs.length ? 'Default input' : 'No microphone input detected', '')];
        inputs.forEach((device, index) => {
          const label = device.label || `Microphone ${index + 1}`;
          const isLoopback = /stereo\s*mix|loopback|what\s*u\s*hear/i.test(label);
          options.push(new Option(isLoopback ? `${label} — speaker playback, not a mic` : label, device.deviceId));
        });
        el.assistantMicDevice.replaceChildren(...options);
        if (inputs.some((device) => device.deviceId === previous)) el.assistantMicDevice.value = previous;
        el.assistantMicDevice.disabled = inputs.length === 0;
        if (!inputs.length && !assistantVoiceMode) {
          el.assistantMic.title = 'Request microphone access';
          el.assistantStatus.textContent = 'No physical microphone is available to Windows. Connect a USB or headset microphone, or enable audio recording in Remote Desktop and refresh.';
        } else if (inputs.length) {
          el.assistantMic.title = 'Start voice chat';
        }
        return inputs.length;
      } catch (_) {
        el.assistantMicDevice.disabled = true;
        el.assistantMic.disabled = !navigator.mediaDevices?.getUserMedia || !window.MediaRecorder || !window.AudioContext;
        el.assistantStatus.textContent = 'Could not read the microphone list. Press the microphone button to let the browser request permission.';
        return 0;
      }
    }

    function startBrowserSpeechInput() {
      const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
      if (!SpeechRecognition) {
        assistantVoiceMode = false;
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.textContent = '🎙️';
        el.assistantStatus.textContent = 'Browser speech recognition is unavailable. Text chat still works; configure the AI speech service for voice.';
        return;
      }
      const recognition = new SpeechRecognition();
      const selectedLanguage = el.assistantVoiceLanguage.value;
      recognition.lang = selectedLanguage === 'en' ? 'en-US' : 'bn-BD';
      recognition.continuous = false;
      recognition.interimResults = false;
      recognition.maxAlternatives = 1;
      assistantSpeechRecognition = recognition;
      let receivedTranscript = false;
      recognition.onstart = () => {
        el.assistantStatus.textContent = 'Chrome is listening. Speak one request; it will be sent automatically.';
        el.assistantMic.textContent = '⏹️';
      };
      recognition.onresult = (event) => {
        if (receivedTranscript) return;
        const transcript = Array.from(event.results || []).map((result) => result[0]?.transcript || '').join(' ').trim();
        if (!/[\p{L}\p{N}]/u.test(transcript)) return;
        receivedTranscript = true;
        assistantVoiceMode = false;
        assistantSpeechRecognition = null;
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.textContent = '🎙️';
        el.assistantMic.title = 'Speak a request';
        el.assistantInput.value = transcript;
        el.assistantInput.dispatchEvent(new Event('input', { bubbles: true }));
        el.assistantStatus.textContent = `Heard: “${transcript}” · sending…`;
        sendAssistantMessage(transcript);
      };
      recognition.onerror = (event) => {
        if (event.error === 'aborted' || !assistantVoiceMode) return;
        assistantVoiceMode = false;
        assistantSpeechRecognition = null;
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.textContent = '🎙️';
        const messages = {
          'not-allowed': 'Allow microphone access for this site in Chrome, then try again.',
          'service-not-allowed': 'Chrome speech recognition is blocked. Check Chrome microphone and speech settings.',
          'no-speech': 'No speech was heard. Check your default microphone and try again.',
          network: 'Chrome speech recognition needs an internet connection. You can still use text chat.',
        };
        el.assistantStatus.textContent = messages[event.error] || `Speech recognition stopped (${event.error || 'unknown error'}). Try again or use text chat.`;
      };
      recognition.onend = () => {
        if (assistantSpeechRecognition !== recognition) return;
        assistantSpeechRecognition = null;
        if (!assistantVoiceMode) return;
        assistantVoiceMode = false;
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.textContent = '🎙️';
        if (!receivedTranscript) el.assistantStatus.textContent = 'No speech was heard. Check your default microphone and try again.';
      };
      try {
        recognition.start();
      } catch (error) {
        assistantSpeechRecognition = null;
        assistantVoiceMode = false;
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.textContent = '🎙️';
        el.assistantStatus.textContent = error.message || 'Chrome could not start speech recognition. Try again or use text chat.';
      }
    }

    async function startAssistantAudioInput() {
      if (!assistantVoiceMode || assistantMediaRecorder) return;
      if (assistantEnabled && (!assistantAIEnabled || assistantBrowserVoiceFallback)) {
        startBrowserSpeechInput();
        return;
      }
      if (!assistantEnabled) {
        assistantVoiceMode = false;
        el.assistantMic.textContent = '🎙️';
        el.assistantStatus.textContent = 'The voice service is unavailable. Please try again shortly.';
        return;
      }
      el.assistantStatus.textContent = 'Starting the microphone…';
      el.assistantMic.textContent = '…';
      if (!navigator.mediaDevices?.getUserMedia || !window.MediaRecorder || !window.AudioContext) {
        assistantVoiceMode = false;
        el.assistantMic.textContent = '🎙️';
        el.assistantStatus.textContent = 'Microphone recording is not supported in this browser. Use the latest version of Chrome or Edge.';
        return;
      }
      assistantVoiceCancelled = false;
      let micWaitTimer = 0;
      try {
        micWaitTimer = window.setTimeout(() => {
          if (assistantVoiceMode && !assistantMediaStream) {
            el.assistantStatus.textContent = 'Chrome has not provided microphone audio. Check microphone permission and the selected input device.';
          }
        }, 5000);
        const audioConstraints = { echoCancellation: true, noiseSuppression: true, autoGainControl: true };
        if (el.assistantMicDevice.value) audioConstraints.deviceId = { exact: el.assistantMicDevice.value };
        assistantMediaStream = await navigator.mediaDevices.getUserMedia({ audio: audioConstraints });
        const activeAudioTrack = assistantMediaStream.getAudioTracks()[0];
        if (!activeAudioTrack) throw new DOMException('No microphone input track is available.', 'NotFoundError');
        if (/stereo\s*mix|loopback|what\s*u\s*hear/i.test(activeAudioTrack.label)) {
          el.assistantStatus.textContent = 'Stereo Mix captures computer playback. If it does not capture your voice, connect a microphone and select it.';
        }
        window.clearTimeout(micWaitTimer);
        if (!assistantVoiceMode) {
          assistantMediaStream.getTracks().forEach((track) => track.stop());
          assistantMediaStream = null;
          return;
        }
        await refreshAssistantMicDevices();
        assistantAudioContext = new AudioContext();
        await assistantAudioContext.resume();
        const source = assistantAudioContext.createMediaStreamSource(assistantMediaStream);
        const analyser = assistantAudioContext.createAnalyser();
        analyser.fftSize = 512;
        source.connect(analyser);
        const samples = new Uint8Array(analyser.fftSize);
        const chunks = [];
        assistantMediaRecorder = new MediaRecorder(assistantMediaStream);
        const recorder = assistantMediaRecorder;
        let speechDetected = false;
        let lastSoundAt = 0;
        let lastLevelUpdate = 0;
        const startedAt = performance.now();

        recorder.ondataavailable = (event) => { if (event.data.size) chunks.push(event.data); };
        recorder.onerror = () => {
          assistantVoiceMode = false;
          stopAssistantAudioInput();
          el.assistantMic.textContent = '🎙️';
          el.assistantStatus.textContent = 'Microphone recording failed. Check microphone permission and the device, then try again.';
        };
        recorder.onstop = async () => {
          const cancelled = assistantVoiceCancelled;
          const manualStop = assistantManualStop;
          assistantVoiceCancelled = false;
          assistantManualStop = false;
          if (assistantAudioFrame) cancelAnimationFrame(assistantAudioFrame);
          assistantAudioFrame = 0;
          assistantMediaStream?.getTracks().forEach((track) => track.stop());
          if (assistantAudioContext && assistantAudioContext.state !== 'closed') assistantAudioContext.close().catch(() => {});
          assistantMediaStream = null;
          assistantMediaRecorder = null;
          assistantAudioContext = null;
          if (cancelled || !assistantVoiceMode) return;

          const audio = new Blob(chunks, { type: recorder.mimeType || 'audio/webm' });
          if (!audio.size || (!speechDetected && !manualStop)) {
            el.assistantStatus.textContent = 'No speech was recorded. Press Speak again and make sure microphone access is allowed.';
            assistantVoiceMode = false;
            el.assistantMic.textContent = '🎙️';
            return;
          }
          el.assistantStatus.textContent = 'Transcribing speech…';
          try {
            const form = new FormData();
            form.append('audio', audio, 'voice.webm');
            form.append('language', el.assistantVoiceLanguage.value || 'auto');
            const response = await fetch('/api/assistant/transcribe', { method: 'POST', body: form, cache: 'no-store' });
            const data = await response.json().catch(() => ({}));
            if (!response.ok) {
              if ([401, 402, 403, 429, 500, 502, 503].includes(response.status) && browserSpeechRecognitionAvailable) {
                assistantBrowserVoiceFallback = true;
                await refreshAssistantMicDevices();
                el.assistantVoiceNote.textContent = 'AI voice service did not respond. Chrome speech service now uses the Windows default microphone.';
                el.assistantPreviewNotice.textContent = 'AI voice transcription is unavailable, so voice input switched to Chrome speech service. Your chat and ticket/task creation remain available.';
                el.assistantPreviewNotice.classList.remove('hidden');
                el.assistantStatus.textContent = 'Voice service unavailable. Please say that request again; Chrome will recognize it and send it automatically.';
                startBrowserSpeechInput();
                return;
              }
              throw new Error(data.error || `Transcription failed (${response.status})`);
            }
            if (!assistantVoiceMode) return;
            const transcript = String(data.text || '').trim();
            if (!/[\p{L}\p{N}]/u.test(transcript)) throw new Error('No speech was detected. Select a physical microphone and try again.');
            el.assistantInput.value = transcript;
            el.assistantInput.dispatchEvent(new Event('input', { bubbles: true }));
            const conversationMessage = { role: 'user', content: transcript };
            assistantConversation.push(conversationMessage);
            if (assistantConversation.length > 12) assistantConversation.splice(0, assistantConversation.length - 12);
            const voiceBubble = appendAssistantMessage('user', transcript)?.querySelector('p');
            el.assistantStatus.textContent = `Heard: “${transcript}” — edit it if needed. Sending in 3 seconds.`;
            el.assistantSend.disabled = true;
            el.assistantSend.textContent = '…';
            await sleep(3000);
            if (!assistantVoiceMode) {
              el.assistantSend.disabled = !assistantEnabled;
              el.assistantSend.textContent = '↑';
              return;
            }
            const reviewedTranscript = el.assistantInput.value.trim();
            el.assistantSend.disabled = false;
            el.assistantSend.textContent = '↑';
            if (reviewedTranscript) {
              await sendAssistantMessage(reviewedTranscript, '', { conversationMessage, bubble: voiceBubble });
            }
          } catch (error) {
            if (!assistantVoiceMode) return;
            const message = error.message || 'Voice transcription failed.';
            appendAssistantMessage('assistant', message);
            el.assistantStatus.textContent = message;
            await speakAssistantReply(message);
          }
        };

        recorder.start(250);
        el.assistantMic.textContent = '⏹️';
        el.assistantStatus.textContent = 'Listening… Speak, then pause for a second to send automatically.';
        const monitor = () => {
          if (recorder.state !== 'recording') return;
          analyser.getByteTimeDomainData(samples);
          let energy = 0;
          for (const sample of samples) {
            const normalized = (sample - 128) / 128;
            energy += normalized * normalized;
          }
          const volume = Math.sqrt(energy / samples.length);
          const now = performance.now();
          if (volume > 0.012) {
            speechDetected = true;
            lastSoundAt = now;
          }
          if (now - lastLevelUpdate > 400) {
            el.assistantStatus.textContent = speechDetected
              ? 'Voice detected — pause briefly to send.'
              : `Microphone active — speak now (signal ${Math.round(volume * 100)}%)`;
            lastLevelUpdate = now;
          }
          if ((speechDetected && now - lastSoundAt > 2000) || now - startedAt > 25000) {
            recorder.stop();
            return;
          }
          assistantAudioFrame = requestAnimationFrame(monitor);
        };
        assistantAudioFrame = requestAnimationFrame(monitor);
      } catch (error) {
        window.clearTimeout(micWaitTimer);
        assistantVoiceMode = false;
        stopAssistantAudioInput();
        el.assistantMic.textContent = '🎙️';
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.title = 'Start voice chat';
        const message = error.name === 'NotAllowedError'
          ? 'Chrome microphone access is blocked. Allow microphone access for localhost in Site settings, then reload.'
          : error.name === 'NotFoundError'
            ? 'No microphone device was found. Connect a microphone and try again.'
            : error.name === 'OverconstrainedError'
              ? 'The selected microphone is unavailable. Refresh or choose the default input.'
              : error.name === 'NotReadableError'
                ? 'Another app is using the microphone. Close that app and try again.'
            : `Mic error: ${error.name || 'unknown'}`;
        el.assistantStatus.textContent = message;
        refreshAssistantMicDevices();
      }
    }

    function dhakaDateKey(date) {
      return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka', year: 'numeric', month: '2-digit', day: '2-digit' }).format(date);
    }

    function issueCategory(ticket) {
      const text = `${ticket.problem || ''} ${ticket.employee?.Department || ''}`.toLowerCase();
      if (/network|wifi|wi-fi|internet|lan|router|connect/.test(text)) return 'Network';
      if (/email|mail|outlook|gmail/.test(text)) return 'Email';
      if (/printer|print|scanner/.test(text)) return 'Printer';
      if (/account|password|login|access|permission/.test(text)) return 'Account & access';
      if (/software|application|app|system|windows|office/.test(text)) return 'Software';
      if (/pc|computer|laptop|monitor|keyboard|mouse|hardware|device/.test(text)) return 'Hardware';
      return 'Other';
    }

    function renderIssueTypeChart(tickets) {
      const categories = new Map();
      tickets.forEach((ticket) => {
        const name = issueCategory(ticket);
        const item = categories.get(name) || { name, open: 0, resolved: 0, total: 0 };
        item[ticket.status === 'done' ? 'resolved' : 'open']++;
        item.total++;
        categories.set(name, item);
      });
      const rows = [...categories.values()].sort((a, b) => b.total - a.total).slice(0, 5);
      const max = Math.max(1, ...rows.map((row) => row.total));
      el.issueTypeChart.replaceChildren(...rows.map((row) => {
        const wrap = document.createElement('button');
        wrap.type = 'button';
        wrap.className = `block w-full rounded-lg text-left transition hover:bg-slate-50 ${activeIssueFilter === row.name ? 'bg-cyan-50 ring-1 ring-cyan-200' : ''}`;
        wrap.setAttribute('aria-label', `Filter recent tickets by ${row.name}`);
        wrap.addEventListener('click', () => { activeIssueFilter = activeIssueFilter === row.name ? '' : row.name; renderRecentTickets(getRangeTickets(dashboardTickets)); });
        const head = document.createElement('div');
        head.className = 'mb-1 flex justify-between text-xs';
        const name = document.createElement('span'); name.className = 'font-medium text-slate-600'; name.textContent = row.name;
        const total = document.createElement('strong'); total.className = 'text-slate-800'; total.textContent = String(row.total);
        head.append(name, total);
        const track = document.createElement('div'); track.className = 'flex h-5 overflow-hidden rounded-md bg-slate-100';
        const resolved = document.createElement('div'); resolved.className = 'bg-emerald-500'; resolved.style.width = `${row.resolved / max * 100}%`; resolved.title = `Done: ${row.resolved}`;
        const open = document.createElement('div'); open.className = 'bg-cyan-500'; open.style.width = `${row.open / max * 100}%`; open.title = `Open: ${row.open}`;
        track.append(resolved, open); wrap.append(head, track); return wrap;
      }));
      if (!rows.length) el.issueTypeChart.textContent = 'No tickets yet';
    }

    function renderCategoryChart(tickets) {
      const values = new Map();
      tickets.filter((ticket) => ticket.status === 'done').forEach((ticket) => {
        const name = issueCategory(ticket); values.set(name, (values.get(name) || 0) + 1);
      });
      const rows = [...values.entries()].sort((a, b) => b[1] - a[1]).slice(0, 5);
      const max = Math.max(1, ...rows.map((row) => row[1]));
      el.categoryChart.replaceChildren(...rows.map(([name, count]) => {
        const column = document.createElement('div'); column.className = 'flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1';
        const value = document.createElement('span'); value.className = 'text-[10px] font-bold text-slate-600'; value.textContent = String(count);
        const bar = document.createElement('div'); bar.className = 'w-full max-w-10 rounded-t-md bg-cyan-600'; bar.style.height = `${Math.max(5, count / max * 72)}%`;
        const label = document.createElement('span'); label.className = 'w-full truncate text-center text-[9px] text-slate-500'; label.textContent = name;
        column.append(value, bar, label); return column;
      }));
      if (!rows.length) el.categoryChart.textContent = 'No done tickets yet';
    }

    function renderMonthlyChart(tickets) {
      const months = Array.from({ length: 12 }, (_, index) => {
        const date = new Date(); date.setDate(1); date.setMonth(date.getMonth() - (11 - index));
        return { year: date.getFullYear(), month: date.getMonth(), label: new Intl.DateTimeFormat('en', { month: 'short' }).format(date), open: 0, resolved: 0 };
      });
      const byMonth = new Map(months.map((item, index) => [`${item.year}-${item.month}`, index]));
      tickets.forEach((ticket) => { const date = new Date(ticket.created_at); const index = byMonth.get(`${date.getFullYear()}-${date.getMonth()}`); if (index !== undefined) months[index][ticket.status === 'done' ? 'resolved' : 'open']++; });
      const width = 900, height = 230, left = 36, right = 12, top = 18, bottom = 32;
      const max = Math.max(1, ...months.map((m) => Math.max(m.open, m.resolved)));
      const x = (i) => left + i * (width - left - right) / (months.length - 1);
      const y = (v) => height - bottom - v / max * (height - top - bottom);
      const poly = (key, color) => `<polyline fill="none" stroke="${color}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" points="${months.map((m, i) => `${x(i)},${y(m[key])}`).join(' ')}"/>`;
      const dots = (key, color) => months.map((m, i) => `<circle cx="${x(i)}" cy="${y(m[key])}" r="4" fill="white" stroke="${color}" stroke-width="2"><title>${m.label}: ${m[key]}</title></circle>`).join('');
      const grid = [0, .25, .5, .75, 1].map((fraction) => { const yy = y(max * fraction); return `<line x1="${left}" x2="${width - right}" y1="${yy}" y2="${yy}" stroke="#e2e8f0" stroke-dasharray="3 5"/><text x="${left - 8}" y="${yy + 4}" text-anchor="end" fill="#94a3b8" font-size="10">${Math.round(max * fraction)}</text>`; }).join('');
      const labels = months.map((m, i) => `<text x="${x(i)}" y="${height - 8}" text-anchor="middle" fill="#94a3b8" font-size="10">${m.label}</text>`).join('');
      el.monthlyChart.innerHTML = `<svg viewBox="0 0 ${width} ${height}" class="w-full" role="img" aria-label="Tickets created by month, grouped by current status">${grid}${poly('resolved', '#f0a51b')}${poly('open', '#27b99c')}${dots('resolved', '#f0a51b')}${dots('open', '#27b99c')}${labels}</svg>`;
    }

    function getRangeTickets(tickets) {
      const range = el.analyticsRange.value;
      if (range === 'all') return tickets;
      const cutoff = Date.now() - Number(range) * 24 * 60 * 60 * 1000;
      return tickets.filter((ticket) => new Date(ticket.created_at).getTime() >= cutoff);
    }

    function renderRecentTickets(tickets) {
      const query = el.dashboardSearch.value.trim().toLowerCase();
      const pendingTickets = tickets.filter((ticket) => ticket.status === 'pending');
      const filtered = pendingTickets.filter((ticket) => {
        if (activeIssueFilter && issueCategory(ticket) !== activeIssueFilter) return false;
        const haystack = `${ticket.ticket_number} ${ticket.employee?.Name || ''} ${ticket.problem || ''} ${ticket.assigned_to || ''}`.toLowerCase();
        return !query || haystack.includes(query);
      });
      const recent = [...filtered].sort((a, b) => new Date(b.created_at) - new Date(a.created_at)).slice(0, 8);
      el.recentTicketCount.textContent = `${recent.length} shown · ${filtered.length} matching · ${pendingTickets.length} pending in range`;
      el.dashboardEmpty.classList.toggle('hidden', recent.length > 0);
      el.dashboardEmpty.textContent = filtered.length ? 'No pending tickets match these filters.' : 'No pending tickets in this range.';
      el.clearTicketFilters.classList.toggle('hidden', !activeIssueFilter && !query);
      el.clearTicketFilters.textContent = activeIssueFilter ? `Clear ${activeIssueFilter} filter` : 'Clear search';
      el.dashboardRecent.replaceChildren(...recent.map((ticket) => {
        const item = document.createElement('li');
        item.className = 'flex items-start justify-between gap-3 py-3';
        const details = document.createElement('div');
        details.className = 'min-w-0';
        const person = document.createElement('p');
        person.className = 'truncate text-sm font-semibold text-slate-800';
        person.textContent = ticket.employee?.Name || 'Unknown employee';
        const summary = document.createElement('p');
        summary.className = 'truncate text-xs text-slate-500';
        summary.textContent = `${ticket.ticket_number || ''} · ${ticket.problem || 'No description'}${ticket.assigned_to ? ` · ${ticket.assigned_to}` : ''}`;
        const creator = document.createElement('p'); creator.className = 'truncate text-[10px] text-slate-500'; creator.textContent = 'Created by: ' + (ticket.created_by || 'Not recorded');
        details.append(person, summary, creator);
        const status = document.createElement('span');
        status.className = `shrink-0 rounded-full px-2 py-1 text-[10px] font-bold ${ticket.status === 'done' ? 'bg-emerald-100 text-emerald-700' : ticket.status === 'in_progress' ? 'bg-blue-100 text-blue-800' : 'bg-amber-100 text-amber-800'}`;
        status.textContent = ticket.status === 'done' ? 'Done' : ticket.status === 'in_progress' ? 'In progress' : 'Pending';
        item.append(details, status);
        return item;
      }));
    }

    function renderAssigneeWorkload(openTickets) {
      const workload = new Map();
      openTickets.forEach((ticket) => {
        const name = (ticket.assigned_to || '').trim() || 'Unassigned';
        if (!workload.has(name)) workload.set(name, []);
        workload.get(name).push(ticket);
      });
      const groups = [...workload.entries()].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0]));
      el.assigneeWorkload.replaceChildren(...groups.map(([name, tickets]) => {
        const group = document.createElement('details');
        group.className = 'overflow-hidden rounded-xl border border-slate-200 bg-white';
        const summary = document.createElement('summary');
        summary.className = 'flex cursor-pointer list-none items-center justify-between gap-2 px-3 py-2 text-xs hover:bg-slate-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-cyan-500';
        const label = document.createElement('span'); label.className = 'min-w-0 truncate font-semibold text-slate-700'; label.textContent = name;
        const count = document.createElement('span'); count.className = 'shrink-0 rounded-full bg-amber-100 px-2 py-1 font-bold text-amber-800'; count.textContent = `${toEnglishDigits(tickets.length)} Open ▾`; count.title = 'Click to view these open tickets';
        summary.append(label, count);
        const list = document.createElement('ul'); list.className = 'divide-y divide-slate-100 border-t border-slate-100';
        tickets.forEach((ticket) => {
          const item = document.createElement('li'); item.className = 'flex items-center justify-between gap-2 px-3 py-2';
          const info = document.createElement('button'); info.type = 'button'; info.className = 'min-w-0 flex-1 rounded-lg text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-cyan-500'; info.setAttribute('aria-label', `Open full ticket ${ticket.ticket_number || ''}`);
          const person = document.createElement('p'); person.className = 'truncate text-xs font-semibold text-slate-700'; person.textContent = ticket.employee?.Name || ticket.ticket_number;
          const issue = document.createElement('p'); issue.className = 'truncate text-[10px] text-slate-400'; issue.textContent = `${ticket.ticket_number} · ${ticket.status === 'in_progress' ? 'In progress' : 'Pending'} · ${formatDate(ticket.created_at)} · ${ticket.problem || 'No description'}`;
          const priority = (ticket.priority || 'medium').toUpperCase();
          const dueAt = new Date(ticket.sla_due_at || (new Date(ticket.created_at).getTime() + 24 * 60 * 60 * 1000));
          const overdue = !Number.isNaN(dueAt.getTime()) && dueAt.getTime() < Date.now();
          const sla = document.createElement('p'); sla.className = `truncate text-[10px] font-semibold ${overdue ? 'text-rose-600' : 'text-slate-500'}`;
          sla.textContent = `${priority} priority · ${overdue ? 'SLA overdue' : 'SLA due'} ${Number.isNaN(dueAt.getTime()) ? 'not set' : formatDate(dueAt.toISOString())}`;
          const creator = document.createElement('p'); creator.className = 'truncate text-[10px] text-slate-500'; creator.textContent = 'Created by: ' + (ticket.created_by || 'Not recorded');
          info.append(person, issue, creator, sla);
          info.addEventListener('click', () => showResult(ticket));
          const done = document.createElement('button'); done.type = 'button'; done.className = 'shrink-0 rounded-lg bg-emerald-600 px-2 py-1 text-[10px] font-bold text-white hover:bg-emerald-700 disabled:opacity-50'; done.textContent = 'Done';
          done.addEventListener('click', () => convertToDone(ticket.id, done, false));
          item.append(info, done); list.append(item);
        });
        group.append(summary, list); return group;
      }));
      if (!groups.length) el.assigneeWorkload.textContent = 'No open tickets';
      const unassigned = openTickets.filter((ticket) => !(ticket.assigned_to || '').trim()).length;
      el.dashUnassigned.textContent = toEnglishDigits(unassigned);
      const oldest = openTickets.reduce((maxAge, ticket) => Math.max(maxAge, Date.now() - new Date(ticket.created_at).getTime()), 0);
      const oldestDays = openTickets.length ? Math.floor(oldest / 86400000) : 0;
      el.dashOldest.textContent = openTickets.length ? (oldestDays ? `${toEnglishDigits(oldestDays)}d` : '<1d') : '—';
    }

    function renderDashboardViews() {
      const ranged = getRangeTickets(dashboardTickets);
      const days = el.analyticsRange.value;
      el.analyticsRangeHint.textContent = `${days === 'all' ? 'All available' : `Last ${days} days`} · issue charts and recent list`;
      renderIssueTypeChart(ranged);
      renderCategoryChart(ranged);
      renderMonthlyChart(dashboardTickets);
      renderRecentTickets(ranged);
    }

    function renderCombinedPendingQueue(tasks) {
      const pendingTasks = Array.isArray(tasks) ? tasks : [];
      el.combinedPendingTaskCount.textContent = toEnglishDigits(pendingTasks.length);
      el.combinedPendingTaskList.replaceChildren(...pendingTasks.map((task) => {
        const display = taskDisplayFields(task);
        const item = document.createElement('article');
        item.className = 'flex min-w-0 items-start justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4';
        const details = document.createElement('div'); details.className = 'min-w-0 flex-1';
        const description = document.createElement('p'); description.className = 'whitespace-pre-wrap break-words text-sm leading-5 text-slate-700'; description.textContent = display.description || 'No additional details.';
        const meta = document.createElement('div'); meta.className = 'mt-3 grid gap-1 text-xs text-slate-500';
        const creator = document.createElement('span'); creator.textContent = `Given by: ${display.createdBy || 'Unknown'}`;
        const owner = document.createElement('span'); owner.textContent = `Assigned to: ${task.assigned_to || 'Unassigned'}`;
        meta.append(creator, owner); details.append(description, meta);
        const done = document.createElement('button'); done.type = 'button'; done.className = 'shrink-0 rounded-lg border border-emerald-200 bg-white px-2.5 py-1.5 text-xs font-bold text-emerald-700 hover:bg-emerald-50'; done.textContent = 'Mark done';
        done.addEventListener('click', async () => {
          done.disabled = true; done.textContent = 'Saving…';
          const result = await api(`/api/tasks/${task.id}`, { method: 'PATCH', body: JSON.stringify({ status: 'done' }) });
          if (!result.ok) { done.disabled = false; done.textContent = 'Retry'; showToast(result.data.error || 'Could not update task.'); return; }
          window.dispatchEvent(new Event('work-notifications:refresh'));
          loadDashboard();
        });
        item.append(details, done); return item;
      }));
      el.combinedPendingTaskEmpty.classList.toggle('hidden', pendingTasks.length > 0);
    }

    function renderMyAssignedWork(tickets, tasks) {
      const accountNames = new Set([signedInCreatorName, signedInUsername]
        .map((name) => String(name || '').trim().toLocaleLowerCase().replace(/\s+/g, ' '))
        .filter(Boolean));
      el.myAssignedWorkCaption.textContent = signedInCreatorName
        ? `Open tickets and tasks assigned to ${signedInCreatorName}`
        : 'Sign in to see work assigned to your account';
      const matchesAccount = (value) => accountNames.has(String(value || '').trim().toLocaleLowerCase().replace(/\s+/g, ' '));
      const items = [
        ...(Array.isArray(tickets) ? tickets : []).filter((ticket) => matchesAccount(ticket.assigned_to)).map((ticket) => ({ type: 'Ticket', href: '/admin', id: ticket.ticket_number || `#${ticket.id}`, title: ticket.employee?.Name || 'Employee ticket', detail: ticket.problem, status: ticket.status })),
        ...(Array.isArray(tasks) ? tasks : []).filter((task) => matchesAccount(task.assigned_to)).map((task) => ({ type: 'Task', href: '/?view=tasks', id: `TSK-${String(task.id).padStart(6, '0')}`, title: task.title, detail: task.description, status: task.status })),
      ].slice(0, 20);
      el.myAssignedWorkCount.textContent = toEnglishDigits(items.length);
      el.myAssignedWorkList.replaceChildren(...items.map((item) => {
        const link = document.createElement('a');
        link.href = item.href;
        link.className = 'block min-w-0 rounded-xl border border-slate-200 bg-slate-50 p-3 transition hover:border-cyan-300 hover:bg-cyan-50';
        const heading = document.createElement('div'); heading.className = 'flex items-center justify-between gap-2';
        const kind = document.createElement('span'); kind.className = 'text-[10px] font-extrabold uppercase tracking-wider text-cyan-700'; kind.textContent = item.type;
        const state = document.createElement('span'); state.className = 'rounded-full bg-white px-2 py-1 text-[10px] font-bold capitalize text-slate-600'; state.textContent = String(item.status || 'pending').replace(/_/g, ' ');
        heading.append(kind, state);
        const title = document.createElement('p'); title.className = 'mt-1 truncate text-sm font-bold text-slate-800'; title.textContent = `${item.id} · ${item.title || 'Work item'}`;
        const detail = document.createElement('p'); detail.className = 'mt-1 line-clamp-2 text-xs text-slate-500'; detail.textContent = item.detail || 'No additional details.';
        link.append(heading, title, detail);
        return link;
      }));
      el.myAssignedWorkEmpty.classList.toggle('hidden', items.length > 0);
      if (!accountNames.size) el.myAssignedWorkEmpty.textContent = 'Sign in to see your assigned tickets and tasks.';
      else el.myAssignedWorkEmpty.textContent = 'No open tickets or tasks assigned to you.';
    }

    async function loadInventorySummary() {
      const result = await api('/api/platform/inventory/summary');
      if (!result.ok) throw new Error('Inventory totals are unavailable.');
      const summary = result.data.summary || {};
      const totals = {
        dashboardInventoryTotal: summary.total_units,
        dashboardInventoryAvailable: summary.available_units,
        dashboardInventoryIssued: summary.issued_units,
        dashboardInventoryLow: summary.low_stock_items,
        dashboardInventoryOverdue: summary.overdue_loans,
      };
      Object.entries(totals).forEach(([id, value]) => { $(id).textContent = toEnglishDigits(Number(value || 0)); });
      const low = Number(summary.low_stock_items || 0);
      const overdue = Number(summary.overdue_loans || 0);
      $('dashboardInventoryStatus').textContent = Number(summary.total_units || 0) === 0
        ? 'No stock registered yet. Add your starting stock in Inventory.'
        : low || overdue
          ? `${toEnglishDigits(low)} low-stock item(s) and ${toEnglishDigits(overdue)} overdue loan(s) need attention.`
          : 'Stock levels and employee allocations are up to date.';
    }

    async function loadDashboard() {
      loadInventorySummary().catch(() => {
        $('dashboardInventoryStatus').textContent = 'Inventory totals could not load. Open Inventory to retry.';
      });
      el.dashboardRefresh.disabled = true;
      el.dashboardRefresh.textContent = 'Refreshing…';
      el.dashboardUpdated.textContent = 'Refreshing…';
      el.dashboardError.classList.add('hidden');
      el.dashboardRetryButton.classList.add('hidden');
      try {
        const fresh = `&_refresh=${Date.now()}`;
        const [all, pending, inProgress, done, pendingTasksResult, inProgressTasksResult] = await Promise.all([
          apiAllPages('/api/tickets?limit=10000' + fresh, 'tickets'),
          apiAllPages('/api/tickets?status=pending&limit=10000' + fresh, 'tickets'),
          apiAllPages('/api/tickets?status=in_progress&limit=10000' + fresh, 'tickets'),
          api('/api/tickets?status=done&limit=1' + fresh),
          apiAllPages('/api/tasks?status=pending&limit=10000' + fresh, 'tasks'),
          apiAllPages('/api/tasks?status=in_progress&limit=10000' + fresh, 'tasks'),
        ]);
        if (!all.ok || !pending.ok || !inProgress.ok || !done.ok || !pendingTasksResult.ok || !inProgressTasksResult.ok) throw new Error('Dashboard data could not be loaded.');
        const tickets = Array.isArray(all.data.tickets) ? all.data.tickets : [];
        dashboardTickets = tickets;
        const pendingTickets = Array.isArray(pending.data.tickets) ? pending.data.tickets : [];
        const inProgressTickets = Array.isArray(inProgress.data.tickets) ? inProgress.data.tickets : [];
        const openTickets = [...pendingTickets, ...inProgressTickets];
        const openTotal = Number(pending.data.total || 0) + Number(inProgress.data.total || 0);
        const pendingTasks = Array.isArray(pendingTasksResult.data.tasks) ? pendingTasksResult.data.tasks : [];
        const inProgressTasks = Array.isArray(inProgressTasksResult.data.tasks) ? inProgressTasksResult.data.tasks : [];
        el.combinedPendingTicketCount.textContent = toEnglishDigits(openTotal);
        renderCombinedPendingQueue(pendingTasks);
        renderMyAssignedWork(openTickets, [...pendingTasks, ...inProgressTasks]);
        const doneTotal = Number(done.data.total || 0);
        const total = Number(all.data.total ?? (openTotal + doneTotal));
        const todayKey = dhakaDateKey(new Date());
        const today = tickets.filter((ticket) => dhakaDateKey(new Date(ticket.created_at)) === todayKey).length;
        const rate = total ? Math.round(doneTotal / total * 100) : 0;
        el.dashTotal.textContent = toEnglishDigits(total);
        el.dashPending.textContent = toEnglishDigits(openTotal);
        el.dashDone.textContent = toEnglishDigits(doneTotal);
        el.dashToday.textContent = toEnglishDigits(today);
        el.dashboardCompletionRate.textContent = `${toEnglishDigits(rate)}%`;
        el.dashboardProgress.style.width = `${rate}%`;
        const circumference = 2 * Math.PI * 58;
        const doneLength = total ? doneTotal / total * circumference : 0;
        const pendingLength = total ? openTotal / total * circumference : 0;
        el.donutDone.setAttribute('stroke-dasharray', `${doneLength} ${circumference - doneLength}`);
        el.donutPending.setAttribute('stroke-dasharray', `${pendingLength} ${circumference - pendingLength}`);
        el.donutPending.setAttribute('stroke-dashoffset', `${-doneLength}`);
        el.donutDoneLabel.textContent = toEnglishDigits(doneTotal);
        el.donutPendingLabel.textContent = toEnglishDigits(openTotal);
        el.donutTotalLabel.textContent = toEnglishDigits(total);
        renderAssigneeWorkload(openTickets);
        renderDashboardViews();
        el.dashboardUpdated.textContent = `Updated ${new Intl.DateTimeFormat('en-GB', { hour: 'numeric', minute: '2-digit', timeZone: 'Asia/Dhaka' }).format(new Date())}`;
      } catch (error) {
        el.dashboardError.textContent = error.message || 'Dashboard data could not be loaded.';
        el.dashboardError.classList.remove('hidden');
        el.dashboardRetryButton.classList.remove('hidden');
        el.dashboardUpdated.textContent = 'Refresh failed';
      } finally {
        el.dashboardRefresh.textContent = '↻ Refresh';
        el.dashboardRefresh.disabled = false;
      }
    }

    // ---------- Toasts ----------
    let toastTimer = null;
    function showToast(message, type = 'error') {
      const isError = type === 'error';
      el.toastText.textContent = message;
      el.toastIcon.textContent = isError ? '⚠️' : 'ℹ️';
      el.toastBox.classList.toggle('bg-red-600', isError);
      el.toastBox.classList.toggle('bg-slate-800', !isError);
      el.toastBox.classList.remove('-translate-y-24', 'opacity-0');
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => el.toastBox.classList.add('-translate-y-24', 'opacity-0'), 3500);
    }

    // ---------- Autocomplete ----------
    function toggleClear() {
      el.clearBtn.classList.toggle('hidden', el.nameInput.value.length === 0);
    }

    function showSuggestions() {
      show(el.suggestions);
      el.nameInput.setAttribute('aria-expanded', 'true');
    }

    function hideSuggestions() {
      hide(el.suggestions);
      el.nameInput.setAttribute('aria-expanded', 'false');
      el.nameInput.removeAttribute('aria-activedescendant');
      state.activeIndex = -1;
    }

    function appendHighlighted(parent, text, q) {
      const idx = q ? text.toLowerCase().indexOf(q.toLowerCase()) : -1;
      if (idx < 0) { parent.append(text); return; }
      const mark = document.createElement('mark');
      mark.className = 'rounded-sm bg-blue-100 text-blue-700';
      mark.textContent = text.slice(idx, idx + q.length);
      parent.append(text.slice(0, idx), mark, text.slice(idx + q.length));
    }

    function renderSuggestions(matches, q = '') {
      state.matches = matches;
      state.activeIndex = -1;
      el.suggestions.replaceChildren();

      if (matches.length === 0) {
        const li = document.createElement('li');
        li.className = 'px-4 py-3 text-sm text-slate-500';
        li.textContent = '😕 No matching employee found. Check the spelling.';
        el.suggestions.append(li);
        showSuggestions();
        return;
      }

      // Add a badge to duplicate names so users can choose by ID or department.
      const nameCount = {};
      matches.forEach((m) => { const k = m.Name.toLowerCase(); nameCount[k] = (nameCount[k] || 0) + 1; });

      matches.forEach((emp, i) => {
        const li = document.createElement('li');
        li.id = 'opt-' + i;
        li.setAttribute('role', 'option');
        li.setAttribute('aria-selected', 'false');
        li.className = 'cursor-pointer px-4 py-3 transition-colors hover:bg-blue-50 aria-selected:bg-blue-50';

        const nameRow = document.createElement('p');
        nameRow.className = 'flex flex-wrap items-center gap-2 font-semibold text-slate-800';
        const nameSpan = document.createElement('span');
        appendHighlighted(nameSpan, emp.Name, q);
        nameRow.append(nameSpan);
        if (nameCount[emp.Name.toLowerCase()] > 1) {
          const badge = document.createElement('span');
          badge.className = 'rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800';
          badge.textContent = 'Duplicate name';
          nameRow.append(badge);
        }

        const meta = document.createElement('p');
        meta.className = 'mt-0.5 text-sm text-slate-500';
        meta.textContent = `${emp.EmployeeID || '—'} • ${emp.Department || '—'}`;

        li.append(nameRow, meta);
        li.addEventListener('mousedown', (e) => e.preventDefault()); // Keep the input focused.
        li.addEventListener('click', () => selectEmployee(emp));
        el.suggestions.append(li);
      });
      showSuggestions();
    }

    async function searchEmployees(q) {
      const seq = ++state.searchSeq;
      try {
        const { ok, data } = await api('/api/search?q=' + encodeURIComponent(q));
        if (seq !== state.searchSeq) return; // More text was entered during the request.
        if (!ok) throw new Error(data.error || 'search failed');
        renderSuggestions(Array.isArray(data.matches) ? data.matches : [], q);
      } catch (_) {
        if (seq === state.searchSeq) showToast('Search failed. Check that the server is running.');
      }
    }

    function moveActive(delta) {
      const items = el.suggestions.querySelectorAll('[role="option"]');
      const n = items.length;
      if (!n) return;
      state.activeIndex = state.activeIndex < 0
        ? (delta > 0 ? 0 : n - 1)
        : (state.activeIndex + delta + n) % n;
      items.forEach((li, i) => li.setAttribute('aria-selected', String(i === state.activeIndex)));
      const active = items[state.activeIndex];
      el.nameInput.setAttribute('aria-activedescendant', active.id);
      active.scrollIntoView({ block: 'nearest' });
    }

    function hideTicketAssigneeSuggestions() {
      hide(el.assignedToSuggestions);
      el.assignedToInput.setAttribute('aria-expanded', 'false');
      el.assignedToInput.removeAttribute('aria-activedescendant');
      ticketAssigneeActiveIndex = -1;
    }

    function renderTicketAssigneeSuggestions(query = el.assignedToInput.value) {
      const search = String(query || '').trim();
      ticketAssigneeMatches = assistantAssignees.filter((name) => assistantAssigneeMatches(name, search));
      ticketAssigneeActiveIndex = -1;
      el.assignedToSuggestions.replaceChildren(...ticketAssigneeMatches.map((name, index) => {
        const option = document.createElement('li');
        option.id = `assigned-to-option-${index}`;
        option.setAttribute('role', 'option');
        option.setAttribute('aria-selected', 'false');
        option.className = 'cursor-pointer px-3 py-2.5 text-sm text-slate-700 transition-colors hover:bg-blue-50 aria-selected:bg-blue-50 dark:text-slate-100 dark:hover:bg-slate-700 dark:aria-selected:bg-slate-700';
        option.textContent = name;
        option.addEventListener('mousedown', (event) => event.preventDefault());
        option.addEventListener('click', () => {
          el.assignedToInput.value = name;
          hideTicketAssigneeSuggestions();
        });
        return option;
      }));
      if (!ticketAssigneeMatches.length) {
        hideTicketAssigneeSuggestions();
        return;
      }
      show(el.assignedToSuggestions);
      el.assignedToInput.setAttribute('aria-expanded', 'true');
    }

    function moveTicketAssigneeActive(delta) {
      const options = el.assignedToSuggestions.querySelectorAll('[role="option"]');
      if (!options.length) return;
      ticketAssigneeActiveIndex = ticketAssigneeActiveIndex < 0
        ? (delta > 0 ? 0 : options.length - 1)
        : (ticketAssigneeActiveIndex + delta + options.length) % options.length;
      options.forEach((option, index) => option.setAttribute('aria-selected', String(index === ticketAssigneeActiveIndex)));
      const active = options[ticketAssigneeActiveIndex];
      el.assignedToInput.setAttribute('aria-activedescendant', active.id);
      active.scrollIntoView({ block: 'nearest' });
    }

    el.assignedToInput.addEventListener('focus', () => renderTicketAssigneeSuggestions());
    el.assignedToInput.addEventListener('input', () => renderTicketAssigneeSuggestions());
    el.assignedToInput.addEventListener('blur', () => setTimeout(hideTicketAssigneeSuggestions, 120));
    el.assignedToInput.addEventListener('keydown', (event) => {
      const open = !el.assignedToSuggestions.classList.contains('hidden') && ticketAssigneeMatches.length > 0;
      if (event.key === 'ArrowDown' && open) { event.preventDefault(); moveTicketAssigneeActive(1); }
      else if (event.key === 'ArrowUp' && open) { event.preventDefault(); moveTicketAssigneeActive(-1); }
      else if ((event.key === 'Enter' || (event.key === 'Tab' && !event.shiftKey)) && open) {
        const index = ticketAssigneeActiveIndex >= 0 ? ticketAssigneeActiveIndex : ticketAssigneeMatches.length === 1 ? 0 : -1;
        if (index >= 0) {
          if (event.key === 'Tab') event.preventDefault();
          el.assignedToInput.value = ticketAssigneeMatches[index];
          hideTicketAssigneeSuggestions();
          if (event.key === 'Tab') el.doneBtn.focus();
        } else if (event.key === 'Tab') {
          event.preventDefault();
          moveTicketAssigneeActive(1);
        }
      } else if (event.key === 'Escape' && open) {
        event.preventDefault();
        hideTicketAssigneeSuggestions();
      }
    });

    function taskAssignmentCandidates() {
      const names = [...assistantAssignees];
      const current = editingTaskId === null ? '' : String(taskEntries.find((task) => task.id === editingTaskId)?.assigned_to || '').trim();
      if (current && !names.some((name) => name.toLocaleLowerCase() === current.toLocaleLowerCase())) names.unshift(current);
      return names;
    }

    function hideTaskAssigneeSuggestions() {
      hide(el.taskAssigneeSuggestions);
      el.taskAssigneeInput.setAttribute('aria-expanded', 'false');
      el.taskAssigneeInput.removeAttribute('aria-activedescendant');
      taskAssigneeActiveIndex = -1;
    }

    function renderTaskAssigneeSuggestions(query = el.taskAssigneeInput.value) {
      const search = String(query || '').trim();
      taskAssigneeMatches = taskAssignmentCandidates().filter((name) => assistantAssigneeMatches(name, search));
      taskAssigneeActiveIndex = -1;
      if (!taskAssigneeMatches.length) {
        const empty = document.createElement('li');
        empty.setAttribute('role', 'presentation');
        empty.className = 'px-3 py-2.5 text-sm text-slate-500';
        empty.textContent = search ? 'No active team member matches. Check the spelling or leave this unassigned.' : 'No active team members are available right now.';
        el.taskAssigneeSuggestions.replaceChildren(empty);
        show(el.taskAssigneeSuggestions);
        el.taskAssigneeInput.setAttribute('aria-expanded', 'true');
        el.taskAssigneeInput.removeAttribute('aria-activedescendant');
        return;
      }
      el.taskAssigneeSuggestions.replaceChildren(...taskAssigneeMatches.map((name, index) => {
        const option = document.createElement('li');
        option.id = `task-assignee-option-${index}`;
        option.setAttribute('role', 'option');
        option.setAttribute('aria-selected', 'false');
        option.className = 'cursor-pointer px-3 py-2.5 text-sm text-slate-700 transition-colors hover:bg-violet-50 aria-selected:bg-violet-50 dark:text-slate-100 dark:hover:bg-slate-700 dark:aria-selected:bg-slate-700';
        option.textContent = name;
        option.addEventListener('mousedown', (event) => event.preventDefault());
        option.addEventListener('click', () => {
          el.taskAssigneeInput.value = name;
          hideTaskAssigneeSuggestions();
        });
        return option;
      }));
      show(el.taskAssigneeSuggestions);
      el.taskAssigneeInput.setAttribute('aria-expanded', 'true');
    }

    function moveTaskAssigneeActive(delta) {
      const options = el.taskAssigneeSuggestions.querySelectorAll('[role="option"]');
      if (!options.length) return;
      taskAssigneeActiveIndex = taskAssigneeActiveIndex < 0
        ? (delta > 0 ? 0 : options.length - 1)
        : (taskAssigneeActiveIndex + delta + options.length) % options.length;
      options.forEach((option, index) => option.setAttribute('aria-selected', String(index === taskAssigneeActiveIndex)));
      const active = options[taskAssigneeActiveIndex];
      el.taskAssigneeInput.setAttribute('aria-activedescendant', active.id);
      active.scrollIntoView({ block: 'nearest' });
    }

    el.taskAssigneeInput.addEventListener('focus', () => renderTaskAssigneeSuggestions());
    el.taskAssigneeInput.addEventListener('input', () => {
      el.taskFormError.classList.add('hidden');
      renderTaskAssigneeSuggestions();
    });
    el.taskAssigneeInput.addEventListener('blur', () => setTimeout(hideTaskAssigneeSuggestions, 120));
    el.taskAssigneeInput.addEventListener('keydown', (event) => {
      const open = !el.taskAssigneeSuggestions.classList.contains('hidden') && taskAssigneeMatches.length > 0;
      if (event.key === 'ArrowDown' && open) { event.preventDefault(); moveTaskAssigneeActive(1); }
      else if (event.key === 'ArrowUp' && open) { event.preventDefault(); moveTaskAssigneeActive(-1); }
      else if ((event.key === 'Enter' || (event.key === 'Tab' && !event.shiftKey)) && open) {
        const index = taskAssigneeActiveIndex >= 0 ? taskAssigneeActiveIndex : taskAssigneeMatches.length === 1 ? 0 : -1;
        if (index >= 0) {
          if (event.key === 'Tab') event.preventDefault();
          el.taskAssigneeInput.value = taskAssigneeMatches[index];
          hideTaskAssigneeSuggestions();
          if (event.key === 'Tab') el.taskSubmitButton.focus();
        } else if (event.key === 'Tab') {
          event.preventDefault();
          moveTaskAssigneeActive(1);
        }
      } else if (event.key === 'Escape' && open) {
        event.preventDefault();
        hideTaskAssigneeSuggestions();
      }
    });

    el.nameInput.addEventListener('input', () => {
      if (state.selected && el.nameInput.value !== state.selected.Name) clearSelection();
      toggleClear();
      clearTimeout(debounceTimer);
      const q = el.nameInput.value.trim();
      if (!q) { state.searchSeq++; hideSuggestions(); return; }
      debounceTimer = setTimeout(() => searchEmployees(q), DEBOUNCE_MS);
    });

    el.nameInput.addEventListener('keydown', (e) => {
      const open = !el.suggestions.classList.contains('hidden') && state.matches.length > 0;
      if (e.key === 'Tab' && !e.shiftKey && open) {
        if (state.activeIndex >= 0 || state.matches.length === 1) {
          e.preventDefault();
          const index = state.activeIndex >= 0 ? state.activeIndex : 0;
          selectEmployee(state.matches[index], { focusProblem: true });
        } else {
          // Do not guess when several employees match: first Tab highlights
          // the first result, and the next Tab accepts the highlighted one.
          e.preventDefault();
          moveActive(1);
        }
        return;
      }
      if (e.key === 'Tab' && !e.shiftKey && state.selected) {
        e.preventDefault();
        el.problemInput.focus();
        return;
      }
      if (e.key === 'ArrowDown' && open) { e.preventDefault(); moveActive(1); }
      else if (e.key === 'ArrowUp' && open) { e.preventDefault(); moveActive(-1); }
      else if (e.key === 'Enter' && open) {
        e.preventDefault();
        const i = state.activeIndex >= 0 ? state.activeIndex : (state.matches.length === 1 ? 0 : -1);
        if (i >= 0) selectEmployee(state.matches[i]);
      } else if (e.key === 'Escape') {
        hideSuggestions();
      }
    });

    el.nameInput.addEventListener('blur', () => setTimeout(hideSuggestions, 120));
    el.nameInput.addEventListener('focus', () => {
      if (!state.selected && el.nameInput.value.trim() && el.suggestions.children.length) showSuggestions();
    });

    el.clearBtn.addEventListener('click', () => {
      el.nameInput.value = '';
      state.searchSeq++;
      clearSelection();
      hideSuggestions();
      toggleClear();
      el.nameInput.focus();
    });

    // ---------- Selection ----------
    function selectEmployee(emp, { focusProblem = window.matchMedia('(pointer: fine)').matches } = {}) {
      state.selected = emp;
      el.nameInput.value = emp.Name;
      el.assetTagInput.value = '';
      toggleClear();
      hideSuggestions();

      el.cardName.textContent = emp.Name;
      el.cardEmpId.textContent = emp.EmployeeID || '—';
      el.cardDept.textContent = emp.Department || '—';
      if (emp.Email) {
        el.cardEmail.textContent = emp.Email;
        el.cardEmail.className = 'min-w-0 break-all text-slate-700';
      } else {
        el.cardEmail.textContent = 'No email address';
        el.cardEmail.className = 'min-w-0 break-all font-medium text-amber-700';
      }
      el.cardPhone.textContent = emp.Phone || '—';
      el.doneSub.textContent = emp.Email ? 'An email will be sent' : 'No email address — ticket will only be saved';
      loadEmployeeAssets(emp);

      hide(el.hint);
      show(el.employeeCard);
      show(el.ticketDetails);
      show(el.actionButtons);
      el.nameInput.blur(); // Close the on-screen keyboard on mobile.
      el.actionButtons.scrollIntoView({ behavior: reducedMotion ? 'auto' : 'smooth', block: 'nearest' });
      if (focusProblem) requestAnimationFrame(() => el.problemInput.focus({ preventScroll: true }));
    }

    async function loadEmployeeAssets(employee) {
      const sequence = ++assetLookupSequence;
      el.employeeAssetOptions.replaceChildren();
      el.assetTagHint.textContent = 'Looking up assigned assets…';
      const query = employee.EmployeeID || employee.Name;
      try {
        const { ok, data } = await api('/api/platform/assets?q=' + encodeURIComponent(query));
        if (sequence !== assetLookupSequence) return;
        if (!ok) throw new Error('asset list unavailable');
        const assets = (Array.isArray(data.assets) ? data.assets : []).filter((asset) =>
          asset.status === 'assigned' && (
            (employee.EmployeeID && String(asset.assigned_employee_id).toLowerCase() === String(employee.EmployeeID).toLowerCase()) ||
            String(asset.assigned_employee_name).trim().toLowerCase() === String(employee.Name).trim().toLowerCase()
          )
        );
        for (const asset of assets) {
          const option = document.createElement('option');
          option.value = asset.asset_tag;
          option.label = [asset.name, asset.model, asset.serial_number].filter(Boolean).join(' · ');
          el.employeeAssetOptions.append(option);
        }
        el.assetTagHint.textContent = assets.length ? `${assets.length} assigned asset(s) found. Select a tag or enter another one.` : 'No asset records found for this employee. Enter a tag if needed.';
      } catch (_) {
        if (sequence !== assetLookupSequence) return;
        el.assetTagHint.textContent = 'Asset lookup is unavailable. You can enter an asset tag manually.';
      }
    }

    function clearSelection() {
      state.selected = null;
      assetLookupSequence++;
      el.assetTagInput.value = '';
      el.employeeAssetOptions.replaceChildren();
      el.assetTagHint.textContent = 'Assigned equipment tags will appear after you select an employee.';
      hide(el.employeeCard);
      hide(el.ticketDetails);
      hide(el.actionButtons);
      show(el.hint);
    }

    // ---------- Create ticket ----------
    function setBusy(on, activeBtn) {
      state.busy = on;
      [el.doneBtn, el.pendingBtn].forEach((b) => { b.disabled = on; });
      const label = activeBtn && activeBtn.querySelector('[data-label]');
      if (!label) return;
      if (on) {
        label.dataset.original = label.innerHTML;
        label.textContent = '⏳ Saving…';
      } else if (label.dataset.original) {
        label.innerHTML = label.dataset.original;
      }
    }

    async function submitTicket(status) {
      if (!state.selected || state.busy) return;
      if (!el.problemInput.value.trim()) {
        showToast('Enter a problem description.');
        el.problemInput.focus();
        return;
      }
      const btn = status === 'done' ? el.doneBtn : el.pendingBtn;
      setBusy(true, btn);
      try {
        const { status: code, data } = await api('/api/tickets', {
          method: 'POST',
          body: JSON.stringify({
            name: state.selected.Name,
            employee_id: state.selected.EmployeeID,
            status,
            problem: el.problemInput.value.trim(),
            asset_tag: el.assetTagInput.value.trim(),
            assigned_to: el.assignedToInput.value.trim(),
          }),
        });
        if (code === 201) { window.dispatchEvent(new Event('work-notifications:refresh')); showResult(data); loadPending(); loadDashboard(); return; }

        if (code === 409 && Array.isArray(data.matches)) {
          // Show matching employees when the name is ambiguous.
          clearSelection();
          renderSuggestions(data.matches, el.nameInput.value.trim());
          el.nameInput.focus();
        }
        showToast(data.error || `Ticket creation failed (code ${code}).`);
      } catch (_) {
        showToast('Could not reach the server. Check your internet connection.');
      } finally {
        setBusy(false, btn);
      }
    }

    // ---------- Result screen ----------
    const THEMES = {
      done: {
        header: 'bg-gradient-to-br from-emerald-500 to-emerald-600 text-white',
        icon: '✅', title: 'Ticket completed!',
        badge: 'bg-emerald-100 text-emerald-700', badgeText: '✅ Done',
      },
      pending: {
        header: 'bg-gradient-to-br from-amber-400 to-amber-500 text-amber-950',
        icon: '⏳', title: 'Ticket saved as pending',
        badge: 'bg-amber-100 text-amber-800', badgeText: '⏳ Pending',
      },
    };

    function emailMessage(t) {
      if (t.email_sent_at) return '📧 Email sent';
      if (t.email_queued) return '📧 Sending email…';
      if (!(t.employee && t.employee.Email)) return '📭 No email address — email not sent';
      return '📭 Email service is not configured — email not sent';
    }

    function replayAnimation(node, cls) {
      node.classList.remove(cls);
      void node.offsetWidth; // Force reflow to restart the animation.
      node.classList.add(cls);
    }

    function showResult(t) {
      state.ticket = t;
      state.pollToken++;
      const emp = t.employee || {};
      const isDone = t.status === 'done';
      const theme = THEMES[isDone ? 'done' : 'pending'];

      el.resultHeader.className = `${theme.header} px-6 py-8 text-center`;
      el.resultIcon.textContent = theme.icon;
      el.resultTitle.textContent = theme.title;
      el.resultSubtitle.textContent = isDone ? emailMessage(t) : '📭 No email will be sent';

      el.ticketNumber.textContent = t.ticket_number;
      el.rName.textContent = emp.Name || '—';
      el.rEmpId.textContent = emp.EmployeeID || '—';
      el.rDept.textContent = emp.Department || '—';
      el.rProblem.textContent = t.problem || '—';
      el.rAsset.textContent = t.asset_tag || '—';
      el.rCreator.textContent = t.created_by || 'Not recorded';
      el.rAssignee.textContent = t.assigned_to || 'Unassigned';
      el.rEmail.textContent = emp.Email || '—';
      el.rStatus.className = `inline-flex rounded-full px-3 py-1 text-xs font-bold ${theme.badge}`;
      el.rStatus.textContent = theme.badgeText;
      el.rCreated.textContent = formatDate(t.created_at);

      el.pendingNote.classList.toggle('hidden', isDone);
      el.printBtn.classList.toggle('hidden', !isDone);
      el.convertDoneBtn.classList.toggle('hidden', isDone);

      hideSuggestions();
      hide(el.homeScreen);
      show(el.resultScreen);
      replayAnimation(el.resultScreen, 'screen-enter');
      replayAnimation(el.resultIcon, 'stamp');
      window.scrollTo({ top: 0 });

      if (isDone && t.email_queued && !t.email_sent_at) pollEmailStatus(t.id, state.pollToken);
    }

    // Email is sent in the background; poll briefly for delivery status.
    async function pollEmailStatus(id, token) {
      for (let attempt = 0; attempt < 12; attempt++) {
        await sleep(3000);
        if (token !== state.pollToken) return;
        try {
          const { ok, data } = await api('/api/tickets/' + encodeURIComponent(id));
          if (token !== state.pollToken) return;
          if (ok && data.email_sent_at) {
            state.ticket.email_sent_at = data.email_sent_at;
            el.resultSubtitle.textContent = '📧 Email sent';
            return;
          }
        } catch (_) { /* Retry on the next poll. */ }
      }
      if (token === state.pollToken) {
        el.resultSubtitle.textContent = '⚠️ Email delivery is not confirmed yet. Check the server logs.';
      }
    }

    // ---------- Pending → Done ----------
    async function convertToDone(id, btn, showTicketResult = true) {
      if (state.busy) return;
      state.busy = true;
      const original = btn.textContent;
      btn.disabled = true;
      btn.textContent = '⏳ Updating…';
      try {
        const { ok, status, data } = await api(`/api/tickets/${encodeURIComponent(id)}/done`, { method: 'POST' });
        if (ok && data.ticket) {
          if (showTicketResult) showResult(data.ticket);
          showToast(data.message || 'Ticket completed.', 'info');
          window.dispatchEvent(new Event('work-notifications:refresh'));
          loadPending();
          loadDashboard();
          return;
        }
        showToast(data.error || `Could not mark the ticket done (code ${status}).`);
      } catch (_) {
        showToast('Could not reach the server. Check your internet connection.');
      } finally {
        state.busy = false;
        btn.disabled = false;
        btn.textContent = original;
      }
    }

    // ---------- Pending tickets ----------
    function renderPendingItem(t) {
      const li = document.createElement('li');
      li.className = 'flex items-center gap-3 px-5 py-3';

      const info = document.createElement('button');
      info.type = 'button';
      info.className = 'min-w-0 flex-1 rounded-lg text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-blue-500';
      info.setAttribute('aria-label', `View ticket for ${t.employee.Name}`);
      const name = document.createElement('p');
      name.className = 'truncate font-semibold text-slate-800';
      name.textContent = t.employee.Name;
      const meta = document.createElement('p');
      meta.className = 'truncate text-xs text-slate-500';
      meta.textContent = `${t.ticket_number} • ${formatDate(t.created_at)}`;
      info.append(name, meta);
      info.addEventListener('click', () => showResult(t));

      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'shrink-0 rounded-xl bg-emerald-500 px-3 py-2 text-sm font-semibold text-white transition hover:bg-emerald-600 disabled:opacity-60 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-400';
      btn.textContent = '✅ Done';
      btn.addEventListener('click', () => convertToDone(t.id, btn));

      li.append(info, btn);
      return li;
    }

    async function loadPending() {
      try {
        const { ok, data } = await api('/api/tickets?status=pending&limit=20');
        if (!ok) return;
        const list = Array.isArray(data.tickets) ? data.tickets : [];
        el.pendingCount.textContent = toEnglishDigits(data.total ?? list.length);
        el.pendingList.replaceChildren(...list.map(renderPendingItem));
        el.pendingPanel.classList.toggle('hidden', list.length === 0);
      } catch (_) { /* The pending list is optional; ignore failures. */ }
    }

    // ---------- Reset ----------
    function resetForm() {
      state.pollToken++;
      state.ticket = null;
      state.searchSeq++;
      el.nameInput.value = '';
      el.problemInput.value = '';
      el.assetTagInput.value = '';
      ticketKnowledgeSequence++;
      el.ticketKnowledgeList.replaceChildren();
      el.ticketKnowledgeSuggestions.classList.add('hidden');
      el.assignedToInput.value = '';
      hideTicketAssigneeSuggestions();
      clearSelection();
      hideSuggestions();
      toggleClear();
      hide(el.resultScreen);
      show(el.homeScreen);
      replayAnimation(el.homeScreen, 'screen-enter');
      window.scrollTo({ top: 0 });
      el.nameInput.focus();
      loadPending();
    }

    // ---------- Events ----------
    const taskStatusNames = { pending: 'Pending', in_progress: 'In progress', done: 'Done' };

    function setAssistantWorkspace(tasksMode) {
      if (el.assistantPanel.classList.contains('assistant-panel-fullscreen')) el.assistantExpand.click();
      assistantTaskMode = tasksMode;
      if (tasksMode) el.taskAssistantDock.append(el.assistantDemo, el.assistantPanel);
      else el.pendingPanel.after(el.assistantDemo, el.assistantPanel);

      assistantConversation.length = 0;
      assistantConversationEmployeeID = '';
      assistantSearchSequence++;
      clearTimeout(assistantSearchTimer);
      hide(el.assistantEmployeeOptions);
      hide(el.assistantAssigneeOptions);
      clearAssistantEmployee();
      el.assistantInput.value = '';
      el.assistantExamples.classList.add('hidden');
      el.assistantExamples.classList.remove('flex');
      el.assistantExamplesToggle.setAttribute('aria-expanded', 'false');
      assistantVoiceMode = false;
      stopAssistantAudioInput();
      if ('speechSynthesis' in window) window.speechSynthesis.cancel();
      el.assistantMic.setAttribute('aria-pressed', 'false');
      el.assistantMic.textContent = '🎙️';
      el.assistantMic.title = 'Start voice chat';
      el.assistantSpeakToggle.textContent = assistantVoiceReplies ? '🔊' : '◖)))';

      el.assistantTitle.textContent = tasksMode ? 'Task Assistant' : 'Ticket Assistant';
      el.assistantDemoFlow.textContent = tasksMode
        ? 'Type task details → tap a name chip to add an assignee'
        : 'Type employee and issue → tap a name chip to insert a name';
      el.assistantDemoMessage.textContent = tasksMode
        ? 'Training room printer setup korte hobe. Assign to Towhedul Islam.'
        : 'Sumaiya Islam-er laptop-e internet nei. Assign to Rupok Kumar Roy.';
      el.assistantSubtitle.textContent = tasksMode
        ? 'Type task details; tap a name chip to add an assignee. Defaults to Unassigned.'
        : 'Type employee name and issue; tap a name chip to add the assignee';
      el.assistantInput.placeholder = tasksMode ? 'Describe the task; only Assign to is optional…' : 'Ask Ticket Assistant…';
      el.assistantPreviewNotice.textContent = assistantAIEnabled
        ? ''
        : tasksMode
          ? 'Text chat works with the built-in parser. Your signed-in account is Given by; an omitted assignee stays unassigned.'
          : 'Text chat works with the built-in parser. Type employee and issue; tap a name chip to add the assignee.';
      el.assistantPreviewNotice.classList.toggle('hidden', !assistantEnabled || assistantAIEnabled);
      el.assistantMessages.replaceChildren();
      const welcomeMessage = tasksMode
        ? 'Hello! Describe the task in your own words. Your signed-in account is recorded as Given by; without an individual assignee it stays unassigned.'
        : 'Hello! Type employee name and issue. Tap a suggested name to insert the employee or assignee.';
      assistantConversation.push({ role: 'assistant', content: welcomeMessage });
      appendAssistantMessage('assistant', welcomeMessage);
      el.assistantMessages.append(el.assistantPreviewNotice);

      const taskPrompts = [
        ['Task details: Prepare a laptop for Sumaiya. Assign to Towhedul Islam.', 'Laptop setup · Towhedul'],
        ['Task details: Configure the training room printer. Assign to Rupok Kumar Roy.', 'Printer setup · Rupok'],
      ];
      document.querySelectorAll('[data-assistant-prompt]').forEach((button, index) => {
        if (tasksMode) {
          const prompt = taskPrompts[index] || taskPrompts[0];
          button.dataset.assistantPrompt = prompt[0];
          button.textContent = prompt[1];
        } else if (assistantPromptDefaults[index]) {
          button.dataset.assistantPrompt = assistantPromptDefaults[index].prompt;
          button.textContent = assistantPromptDefaults[index].label;
        }
      });
      el.assistantStatus.textContent = tasksMode
        ? (assistantEnabled ? (assistantAIEnabled ? 'Task chat ready · task details first; Given by and Assign to have defaults.' : 'Built-in task chat ready · your signed-in account is shown as Given by.') : 'Chat service is unavailable. Check the app connection and refresh.')
        : (assistantEnabled ? (assistantAIEnabled ? 'Ticket chat ready · create pending tickets by text or voice.' : 'Built-in ticket chat ready · voice availability is shown above.') : 'Chat service is unavailable. Check the app connection and refresh.');
    }

    function switchWorkspace(mode, updateURL = true) {
      const tasksMode = mode === 'tasks';
      const inventoryMode = mode === 'inventory';
      document.body.classList.toggle('inventory-main-panel', inventoryMode);
      if (!inventoryMode && assistantRequestActive && assistantTaskMode !== tasksMode) return;
      if (!inventoryMode && (assistantTaskMode !== tasksMode || el.assistantPanel.parentElement !== (tasksMode ? el.taskAssistantDock : el.ticketSection))) {
        setAssistantWorkspace(tasksMode);
      }
      el.workspaceLayout.classList.toggle('hidden', tasksMode || inventoryMode);
      el.taskWorkspace.classList.toggle('hidden', !tasksMode);
      el.inventoryWorkspace.classList.toggle('hidden', !inventoryMode);
      el.ticketModeButton.classList.toggle('is-active', !tasksMode && !inventoryMode);
      el.taskModeButton.classList.toggle('is-active', tasksMode);
      el.inventoryModeButton.classList.toggle('is-active', inventoryMode);
      el.ticketModeButton.setAttribute('aria-selected', String(!tasksMode && !inventoryMode));
      el.taskModeButton.setAttribute('aria-selected', String(tasksMode));
      el.inventoryModeButton.setAttribute('aria-selected', String(inventoryMode));
      if (updateURL) {
        const url = new URL(window.location.href);
        if (tasksMode) url.searchParams.set('view', 'tasks');
        else if (inventoryMode) url.searchParams.set('view', 'inventory');
        else url.searchParams.delete('view');
        window.history.replaceState({}, '', url);
      }
      if (tasksMode) loadTaskBoard();
      if (inventoryMode) window.dispatchEvent(new Event('inventory:refresh'));
    }

    function taskPriorityLabel(priority) {
      return ({ low: 'Low', medium: 'Medium', high: 'High', urgent: 'Urgent' })[priority] || 'Medium';
    }

    function taskDueLabel(value) {
      if (!value) return 'No due date';
      const date = new Date(value + 'T00:00:00');
      return Number.isNaN(date.getTime()) ? value : new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short', year: 'numeric' }).format(date);
    }

    function localDayKey(value) {
      const date = value instanceof Date ? value : new Date(value);
      if (Number.isNaN(date.getTime())) return '';
      return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
    }

    function getTaskAnalyticsEntries() {
      const range = el.taskAnalyticsRange.value;
      if (range === 'all') return taskEntries;
      const cutoff = new Date();
      cutoff.setDate(cutoff.getDate() - Number(range));
      return taskEntries.filter((task) => {
        const created = task.created_at ? new Date(task.created_at) : null;
        return created && !Number.isNaN(created.getTime()) && created >= cutoff;
      });
    }

    function createTaskBar(label, value, max, color) {
      const row = document.createElement('div');
      row.className = 'task-analytics-row';
      const top = document.createElement('div');
      top.className = 'task-analytics-row-top';
      const name = document.createElement('span'); name.textContent = label;
      const count = document.createElement('strong'); count.textContent = String(value);
      top.append(name, count);
      const track = document.createElement('div'); track.className = 'task-analytics-track';
      const fill = document.createElement('span'); fill.className = `task-analytics-fill ${color}`;
      fill.style.width = `${max ? Math.max(value ? 5 : 0, (value / max) * 100) : 0}%`;
      track.append(fill);
      row.append(top, track);
      return row;
    }

    function renderTaskAnalytics() {
      const entries = getTaskAnalyticsEntries();
      const today = localDayKey(new Date());
      const done = entries.filter((task) => task.status === 'done').length;
      const pending = entries.filter((task) => task.status === 'pending').length;
      const inProgress = entries.filter((task) => task.status === 'in_progress').length;
      const createdToday = entries.filter((task) => task.created_at && localDayKey(task.created_at) === today).length;
      el.taskTotalCount.textContent = toEnglishDigits(entries.length);
      el.taskPendingCount.textContent = toEnglishDigits(pending);
      el.taskInProgressCount.textContent = toEnglishDigits(inProgress);
      el.taskDoneCount.textContent = toEnglishDigits(done);
      el.taskTodayCount.textContent = toEnglishDigits(createdToday);
      const rangeName = el.taskAnalyticsRange.value === 'all' ? 'All available' : `Last ${el.taskAnalyticsRange.value} days`;
      el.taskAnalyticsHint.textContent = `${rangeName} · ${entries.length} tasks included`;

      const statusRows = [
        ['Pending', pending, 'amber'],
        ['In progress', inProgress, 'blue'],
        ['Done', done, 'green'],
      ];
      el.taskStatusChart.replaceChildren(...statusRows.map(([label, value, color]) => createTaskBar(label, value, entries.length, color)));
      const rate = entries.length ? Math.round((done / entries.length) * 100) : 0;
      const completion = document.createElement('p'); completion.className = 'task-analytics-completion';
      completion.textContent = `${rate}% complete`;
      el.taskStatusChart.append(completion);

      const ownerCounts = new Map();
      entries.filter((task) => task.status !== 'done').forEach((task) => {
        const owner = task.assigned_to || 'Unassigned';
        ownerCounts.set(owner, (ownerCounts.get(owner) || 0) + 1);
      });
      const owners = [...ownerCounts.entries()].sort((a, b) => b[1] - a[1]).slice(0, 6);
      const ownerMax = Math.max(0, ...owners.map(([, value]) => value));
      el.taskOwnerChart.replaceChildren(...(owners.length ? owners.map(([label, value]) => createTaskBar(label, value, ownerMax, 'teal')) : [Object.assign(document.createElement('p'), { className: 'task-analytics-empty', textContent: 'No active tasks in this range.' })]));

      const monthBuckets = [];
      const now = new Date();
      for (let offset = 5; offset >= 0; offset--) {
        const date = new Date(now.getFullYear(), now.getMonth() - offset, 1);
        monthBuckets.push({ year: date.getFullYear(), month: date.getMonth(), label: new Intl.DateTimeFormat('en', { month: 'short' }).format(date), count: 0 });
      }
      const monthLookup = new Map(monthBuckets.map((bucket) => [`${bucket.year}-${bucket.month}`, bucket]));
      entries.forEach((task) => {
        if (!task.created_at) return;
        const date = new Date(task.created_at);
        const bucket = monthLookup.get(`${date.getFullYear()}-${date.getMonth()}`);
        if (bucket) bucket.count++;
      });
      const monthMax = Math.max(1, ...monthBuckets.map((bucket) => bucket.count));
      el.taskTrendChart.replaceChildren(...monthBuckets.map((bucket) => {
        const row = document.createElement('div'); row.className = 'task-trend-row';
        const label = document.createElement('span'); label.textContent = bucket.label;
        const track = document.createElement('div'); track.className = 'task-analytics-track';
        const fill = document.createElement('span'); fill.className = 'task-analytics-fill blue'; fill.style.width = `${bucket.count ? Math.max(5, (bucket.count / monthMax) * 100) : 0}%`;
        track.append(fill);
        const count = document.createElement('strong'); count.textContent = String(bucket.count);
        row.append(label, track, count); return row;
      }));
    }

    function taskAssigneeSelect(task) {
      if (currentUserRole !== 'admin' && currentUserRole !== 'manager') {
        const owner = document.createElement('span');
        owner.className = 'task-inline-select';
        owner.textContent = task.assigned_to || 'Unassigned';
        return owner;
      }
      const select = document.createElement('select');
      select.className = 'task-inline-select';
      select.setAttribute('aria-label', `Assign ${task.title}`);
      const options = [...taskAssigneeOptions];
      if (task.assigned_to && !options.includes(task.assigned_to)) options.push(task.assigned_to);
      options.forEach((name) => select.append(new Option(name, name === 'Unassigned' ? '' : name)));
      select.value = task.assigned_to || '';
      select.addEventListener('change', () => updateTask(task.id, { assigned_to: select.value }, select));
      return select;
    }

    function taskDisplayFields(task) {
      let createdBy = String(task.created_by || '').trim();
      let description = String(task.description || '').trim();
      const knownCreator = [...taskAssignees]
        .sort((a, b) => b.length - a.length)
        .find((name) => createdBy.toLocaleLowerCase().startsWith(name.toLocaleLowerCase())
          && !/[\p{L}\p{N}]/u.test(createdBy.slice(name.length, name.length + 1)));
      if (knownCreator && createdBy.length > knownCreator.length) {
        let extra = createdBy.slice(knownCreator.length).trim();
        extra = extra.replace(/^['".,:;\s-]+/, '');
        extra = extra.replace(/^(?:er|r|'s|’s|\u098f\u09b0)\s+/i, '');
        extra = extra.replace(/\b(?:assign(?:ed|ee|ing)?|assing)\b.*$/i, '').trim();
        extra = extra.replace(/\b(?:assign|assing)(?:ed|ee|ing)?(?=[A-Z]).*$/, '').trim();
        if (extra) description = [extra, description].filter(Boolean).join(' ');
        createdBy = knownCreator;
      } else {
        const inline = createdBy.match(/^(.+?)(?:-er|\s+er|\s+r|'s|’s|[- ]\u098f\u09b0)\s*(.+)$/i);
        if (inline) {
          const inferredCreator = inline[1].trim();
          let extra = inline[2].trim().replace(/\b(?:assign(?:ed|ee|ing)?|assing)\b.*$/i, '').trim();
          if (inferredCreator && extra) {
            createdBy = inferredCreator;
            description = [extra, description].filter(Boolean).join(' ');
          }
        }
      }
      return { createdBy: createdBy || 'Not recorded', description };
    }

    function taskCreatorSelect(task) {
      const select = document.createElement('select');
      select.className = 'task-inline-select';
      select.setAttribute('aria-label', `Given by for ${task.title}`);
      const current = taskDisplayFields(task).createdBy;
      select.append(new Option(current, current));
      select.value = current;
      select.disabled = true;
      return select;
    }

    function taskStatusSelect(task) {
      const select = document.createElement('select');
      select.className = `task-status-select status-${task.status}`;
      select.setAttribute('aria-label', `Status for ${task.title}`);
      Object.entries(taskStatusNames).forEach(([value, label]) => select.append(new Option(label, value)));
      select.value = task.status;
      select.addEventListener('change', () => updateTask(task.id, { status: select.value }, select));
      return select;
    }

    function createTaskCard(task) {
      const card = document.createElement('article');
      card.className = `task-card${task.status === 'done' ? ' is-done' : ''}`;
      const display = taskDisplayFields(task);
      const top = document.createElement('div'); top.className = 'task-card-topline';
      const number = document.createElement('span'); number.className = 'task-number'; number.textContent = `TSK-${String(task.id).padStart(6, '0')}`;
      top.append(number);
      const problemBox = document.createElement('div'); problemBox.className = 'task-problem-box';
      const problemLabel = document.createElement('span'); problemLabel.className = 'task-problem-label'; problemLabel.textContent = 'PROBLEM / TASK DETAILS';
      const description = document.createElement('p'); description.className = 'task-card-description'; description.textContent = display.description || 'No extra details';
      problemBox.append(problemLabel, description);
      const requester = document.createElement('div'); requester.className = 'task-card-meta task-card-owner task-card-requester';
      const requesterLabel = document.createElement('span'); requesterLabel.textContent = 'GIVEN BY';
      requester.append(requesterLabel, taskCreatorSelect(task));
      const footer = document.createElement('div'); footer.className = 'task-card-footer';
      const owner = document.createElement('div'); owner.className = 'task-card-owner';
      const ownerLabel = document.createElement('span'); ownerLabel.textContent = 'OWNER';
      owner.append(ownerLabel, taskAssigneeSelect(task));
      const actions = document.createElement('div'); actions.className = 'task-card-actions';
      actions.append(taskStatusSelect(task));
      const history = document.createElement('button'); history.type = 'button'; history.className = 'task-edit-button'; history.textContent = 'History';
      history.dataset.workActivity = 'task'; history.dataset.workId = String(task.id); history.dataset.workTitle = 'TSK-' + String(task.id).padStart(6, '0');
      const edit = document.createElement('button'); edit.type = 'button'; edit.className = 'task-edit-button'; edit.textContent = 'Edit';
      edit.addEventListener('click', () => beginTaskEdit(task));
      actions.append(history, edit); footer.append(owner, actions); card.append(top, problemBox, requester, footer);
      return card;
    }
    function renderTaskBoard() {
      const query = el.taskSearchInput.value.trim().toLocaleLowerCase();
      const openTasks = taskEntries.filter((task) => task.status === 'pending' || task.status === 'in_progress');
      const visible = openTasks.filter((task) => {
        const taskID = String(task.id);
        const text = [task.description, task.created_by, task.assigned_to, taskID, `tsk-${taskID}`, `tsk-${taskID.padStart(6, '0')}`].filter(Boolean).join(' ').toLocaleLowerCase();
        return !query || text.includes(query);
      });
      el.taskList.replaceChildren(...visible.map(createTaskCard));
      el.taskEmptyState.classList.toggle('hidden', visible.length > 0);
      el.taskClearSearchButton.classList.toggle('hidden', !query);
      if (!visible.length) {
        const title = el.taskEmptyState.querySelector('h3');
        const message = el.taskEmptyState.querySelector('p');
        if (query) {
          title.textContent = `No open tasks match “${el.taskSearchInput.value.trim()}”.`;
          message.textContent = 'Try a shorter search, or clear it to see all open tasks.';
        } else if (taskEntries.some((task) => task.status === 'done')) {
          title.textContent = 'All caught up';
          message.textContent = 'There are no open tasks. Review completed work in Task Admin.';
        } else {
          title.textContent = 'No tasks yet';
          message.textContent = 'Create one with the form, or describe the work to Task Assistant.';
        }
      }
      el.taskListSummary.textContent = `${visible.length} shown · ${openTasks.length} open`;
      renderTaskAnalytics();
    }

    async function loadTaskBoard() {
      el.taskRefreshButton.disabled = true;
      el.taskLoadError.classList.add('hidden');
      $('taskRetryLoadButton').classList.add('hidden');
      try {
        await teamDirectoryReady;
        const { ok, data } = await apiAllPages('/api/tasks?limit=10000', 'tasks');
        if (!ok) throw new Error(data.error || 'Tasks could not be loaded.');
        taskEntries = Array.isArray(data.tasks) ? data.tasks : [];
        renderTaskBoard();
      } catch (error) {
        el.taskLoadError.textContent = error.message || 'Tasks could not be loaded.';
        el.taskLoadError.classList.remove('hidden');
        $('taskRetryLoadButton').classList.remove('hidden');
      } finally {
        el.taskRefreshButton.disabled = false;
      }
    }

    function resetTaskForm() {
      editingTaskId = null;
      el.taskCreatedByInput.querySelectorAll('[data-task-legacy]').forEach((option) => option.remove());
      el.taskForm.reset();
      hideTaskAssigneeSuggestions();
      el.taskAssigneeInput.disabled = false;
      if (signedInCreatorName) setTaskCreatorValue(signedInCreatorName);
      el.taskCreatedByInput.disabled = true;
      el.taskCreatorCustomInput.value = '';
      el.taskCreatorCustomInput.required = false;
      el.taskCreatorCustomWrap.classList.add('hidden');
      el.taskFormTitle.textContent = 'Create a task';
      el.taskSubmitButton.textContent = 'Create task';
      el.taskCancelEditButton.classList.add('hidden');
      el.taskFormError.classList.add('hidden');
    }

    function setTaskCreatorValue(value) {
      const creator = el.taskCreatedByInput;
      creator.querySelectorAll('[data-task-legacy]').forEach((option) => option.remove());
      const name = String(value || '').trim();
      if (name && !Array.from(creator.options).some((option) => option.value === name)) {
        const legacyOption = new Option(name, name);
        legacyOption.dataset.taskLegacy = 'true';
        creator.add(legacyOption);
      }
      creator.value = name;
    }

    function toggleTaskCreatorCustomField() {
      const needsCustomName = el.taskCreatedByInput.value === '__other__';
      el.taskCreatorCustomWrap.classList.toggle('hidden', !needsCustomName);
      el.taskCreatorCustomInput.required = needsCustomName;
      if (needsCustomName) el.taskCreatorCustomInput.focus();
      else el.taskCreatorCustomInput.value = '';
    }

    function beginTaskEdit(task) {
      editingTaskId = task.id;
      const display = taskDisplayFields(task);
      el.taskCreatorCustomInput.value = '';
      el.taskCreatorCustomInput.required = false;
      el.taskCreatorCustomWrap.classList.add('hidden');
      el.taskDescriptionInput.value = display.description;
      setTaskCreatorValue(display.createdBy);
      el.taskCreatedByInput.disabled = true;
      el.taskAssigneeInput.value = task.assigned_to || '';
      el.taskAssigneeInput.disabled = currentUserRole !== 'admin' && currentUserRole !== 'manager';
      el.taskFormTitle.textContent = 'Edit task';
      el.taskSubmitButton.textContent = 'Save changes';
      el.taskCancelEditButton.classList.remove('hidden');
      el.taskFormError.classList.add('hidden');
      el.taskForm.scrollIntoView({ behavior: 'smooth', block: 'start' });
      el.taskDescriptionInput.focus({ preventScroll: true });
    }

    async function updateTask(id, changes, control = null) {
      if (control) control.disabled = true;
      try {
        const { ok, data } = await api(`/api/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(changes) });
        if (!ok) throw new Error(data.error || 'Task could not be updated.');
        const index = taskEntries.findIndex((task) => task.id === id);
        if (index >= 0 && data.task) taskEntries[index] = data.task;
        window.dispatchEvent(new Event('work-notifications:refresh'));
        renderTaskBoard();
        showToast('Task updated.', 'info');
      } catch (error) {
        if (control) control.disabled = false;
        showToast(error.message || 'Task could not be updated.');
        loadTaskBoard();
      }
    }

    el.taskForm.addEventListener('submit', async (event) => {
      event.preventDefault();
      el.taskFormError.classList.add('hidden');
      const editing = editingTaskId !== null;
      const payload = {
        description: el.taskDescriptionInput.value.trim(),
        created_by: signedInCreatorName || el.taskCreatedByInput.value.trim(),
      };
      const typedAssignee = el.taskAssigneeInput.value.trim();
      const selectedAssignee = taskAssignmentCandidates().find((name) => name.toLocaleLowerCase() === typedAssignee.toLocaleLowerCase()) || '';
      if (typedAssignee && !selectedAssignee) {
        el.taskFormError.textContent = 'Choose an assignee from the suggestions, or clear the field to leave the task unassigned.';
        el.taskFormError.classList.remove('hidden');
        el.taskAssigneeInput.focus();
        renderTaskAssigneeSuggestions();
        return;
      }
      el.taskSubmitButton.disabled = true;
      el.taskSubmitButton.textContent = editing ? 'Saving changes…' : 'Creating task…';
      try {
        if (!editing || currentUserRole === 'admin' || currentUserRole === 'manager') payload.assigned_to = selectedAssignee;
        if (!editing) payload.title = payload.description.split(/[.!?\n]/)[0].trim().slice(0, 160) || payload.description.slice(0, 160);
        const url = editing ? `/api/tasks/${editingTaskId}` : '/api/tasks';
        const { ok, data } = await api(url, { method: editing ? 'PATCH' : 'POST', body: JSON.stringify(payload) });
        if (!ok) throw new Error(data.error || 'Task could not be saved.');
        if (!editing) window.dispatchEvent(new Event('work-notifications:refresh'));
        const nextCreatedBy = editing ? '' : (data.task?.created_by || signedInCreatorName || payload.created_by);
        const nextAssignee = editing ? '' : payload.assigned_to;
        resetTaskForm();
        if (nextCreatedBy) setTaskCreatorValue(nextCreatedBy);
        if (nextAssignee) el.taskAssigneeInput.value = nextAssignee;
        await loadTaskBoard();
        showToast(editing ? 'Task changes saved.' : 'Task created. Your account and assignee are ready for the next task.', 'info');
        if (!editing) el.taskDescriptionInput.focus({ preventScroll: true });
      } catch (error) {
        el.taskFormError.textContent = error.message || 'Task could not be saved.';
        el.taskFormError.classList.remove('hidden');
      } finally {
        el.taskSubmitButton.disabled = false;
        el.taskSubmitButton.textContent = editingTaskId !== null ? 'Save changes' : 'Create task';
      }
    });

    el.ticketModeButton.addEventListener('click', () => switchWorkspace('tickets'));
    el.taskModeButton.addEventListener('click', () => switchWorkspace('tasks'));
    el.inventoryModeButton.addEventListener('click', () => window.location.assign('/inventory'));
    el.problemInput.addEventListener('input', () => {
      clearTimeout(ticketKnowledgeTimer);
      ticketKnowledgeTimer = window.setTimeout(updateTicketKnowledgeSuggestions, 350);
    });
    el.taskCancelEditButton.addEventListener('click', resetTaskForm);
    el.taskCreatedByInput.addEventListener('change', toggleTaskCreatorCustomField);
    el.taskClearSearchButton.addEventListener('click', () => {
      el.taskSearchInput.value = '';
      renderTaskBoard();
      el.taskSearchInput.focus();
    });
    el.taskRefreshButton.addEventListener('click', loadTaskBoard);
    el.taskAssistantOpenButton.addEventListener('click', () => {
      el.assistantPanel.scrollIntoView({ behavior: 'smooth', block: 'start' });
      window.setTimeout(() => el.assistantInput.focus({ preventScroll: true }), 280);
    });
    el.ticketAssistantOpenButton.addEventListener('click', () => {
      el.assistantPanel.scrollIntoView({ behavior: 'smooth', block: 'start' });
      window.setTimeout(() => el.assistantInput.focus({ preventScroll: true }), 280);
    });
    el.taskCreateOpenButton.addEventListener('click', () => {
      if (editingTaskId !== null) resetTaskForm();
      el.taskForm.scrollIntoView({ behavior: 'smooth', block: 'center' });
      window.setTimeout(() => el.taskDescriptionInput.focus({ preventScroll: true }), 280);
    });
    el.taskSearchInput.addEventListener('input', () => {
      clearTimeout(taskSearchTimer);
      taskSearchTimer = setTimeout(renderTaskBoard, 100);
    });
    el.taskAnalyticsRange.addEventListener('change', renderTaskAnalytics);
    el.taskDescriptionInput.addEventListener('input', () => el.taskFormError.classList.add('hidden'));

    el.doneBtn.addEventListener('click', () => submitTicket('done'));
    el.pendingBtn.addEventListener('click', () => submitTicket('pending'));
    el.dashboardRefresh.addEventListener('click', loadDashboard);
    el.dashboardRetryButton.addEventListener('click', loadDashboard);
    $('taskRetryLoadButton').addEventListener('click', loadTaskBoard);
    el.analyticsRange.addEventListener('change', renderDashboardViews);
    el.dashboardSearch.addEventListener('input', () => renderRecentTickets(getRangeTickets(dashboardTickets)));
    el.clearTicketFilters.addEventListener('click', () => {
      activeIssueFilter = '';
      el.dashboardSearch.value = '';
      renderRecentTickets(getRangeTickets(dashboardTickets));
    });
    document.querySelectorAll('[data-assistant-prompt]').forEach((button) => {
      button.addEventListener('click', () => {
        el.assistantInput.value = button.dataset.assistantPrompt;
        el.assistantInput.focus();
        el.assistantStatus.textContent = 'Example added to the message box. Review it, then press Send.';
      });
    });
    el.assistantDemoUse.addEventListener('click', () => {
      el.assistantInput.value = el.assistantDemoMessage.textContent.trim();
      el.assistantInput.dispatchEvent(new Event('input', { bubbles: true }));
      el.assistantInput.focus();
      el.assistantStatus.textContent = 'Demo message loaded. Press send to try it.';
    });
    el.assistantExamplesToggle.addEventListener('click', () => {
      const expanded = el.assistantExamples.classList.contains('hidden');
      el.assistantExamples.classList.toggle('hidden', !expanded);
      el.assistantExamples.classList.toggle('flex', expanded);
      el.assistantExamplesToggle.setAttribute('aria-expanded', String(expanded));
    });
    el.assistantExpand.addEventListener('click', () => {
      const panel = el.assistantExpand.closest('.assistant-panel');
      const expanded = panel.classList.toggle('assistant-panel-fullscreen');
      if (expanded) {
        panel.before(assistantPanelPlaceholder);
        document.body.append(panel);
      } else if (assistantPanelPlaceholder.parentNode) {
        assistantPanelPlaceholder.replaceWith(panel);
      }
      el.assistantExpand.textContent = expanded ? '×' : '⛶';
      el.assistantExpand.setAttribute('aria-label', expanded ? 'Exit expanded chat' : 'Expand chat');
      el.assistantExpand.title = expanded ? 'Exit expanded chat' : 'Expand chat';
      if (expanded) el.assistantInput.focus();
    });
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && el.assistantExpand.closest('.assistant-panel').classList.contains('assistant-panel-fullscreen')) {
        el.assistantExpand.click();
      }
    });
    el.assistantMic.addEventListener('click', () => {
      if (assistantVoiceMode) {
        if (assistantMediaRecorder?.state === 'recording') {
          assistantManualStop = true;
          assistantVoiceCancelled = false;
          if (assistantAudioFrame) cancelAnimationFrame(assistantAudioFrame);
          assistantAudioFrame = 0;
          el.assistantMic.textContent = '…';
          el.assistantStatus.textContent = 'Recording stopped—transcribing and sending…';
          assistantMediaRecorder.stop();
          return;
        }
        assistantVoiceMode = false;
        stopAssistantAudioInput();
        if ('speechSynthesis' in window) window.speechSynthesis.cancel();
        el.assistantMic.setAttribute('aria-pressed', 'false');
        el.assistantMic.title = 'Start voice chat';
        el.assistantMic.textContent = '🎙️';
        el.assistantStatus.textContent = 'Voice chat is off.';
        return;
      }
      assistantVoiceMode = true;
      el.assistantMic.setAttribute('aria-pressed', 'true');
      el.assistantMic.title = 'Stop voice chat';
      assistantVoiceReplies = true;
      el.assistantSpeakToggle.setAttribute('aria-pressed', 'true');
      el.assistantSpeakToggle.textContent = '🔊';
      el.assistantMic.textContent = '⏹️';
      startAssistantAudioInput();
    });
    el.assistantMicDevice.addEventListener('change', () => {
      const selected = el.assistantMicDevice.selectedOptions[0]?.textContent || 'Default input';
      el.assistantStatus.textContent = /stereo\s*mix|loopback|what\s*u\s*hear/i.test(selected)
        ? `${selected}: This captures speaker playback, not microphone audio.`
        : `Microphone selected: ${selected}. Press Speak to record.`;
    });
    el.assistantMicRefresh.addEventListener('click', async () => {
      if ((!assistantAIEnabled || assistantBrowserVoiceFallback) && browserSpeechRecognitionAvailable) {
        el.assistantStatus.textContent = 'Chrome speech recognition uses the Windows default microphone. Change it in Windows Settings → System → Sound → Input.';
        return;
      }
      if (!assistantAIEnabled && !browserSpeechRecognitionAvailable) {
        el.assistantStatus.textContent = 'Voice input is unavailable in this browser. Text chat still works.';
        return;
      }
      el.assistantStatus.textContent = 'Finding connected microphones…';
      const count = await refreshAssistantMicDevices();
      el.assistantStatus.textContent = count
        ? `${count} microphone(s) found. Choose one from the dropdown and press Speak.`
        : 'No microphone input found. Connect or enable a microphone in Windows Sound > Input, then refresh.';
    });
    navigator.mediaDevices?.addEventListener?.('devicechange', refreshAssistantMicDevices);
    el.assistantSpeakToggle.addEventListener('click', () => {
      assistantVoiceReplies = !assistantVoiceReplies;
      el.assistantSpeakToggle.setAttribute('aria-pressed', String(assistantVoiceReplies));
      el.assistantSpeakToggle.textContent = assistantVoiceReplies ? '🔊' : '◖)))';
      if (!assistantVoiceReplies && 'speechSynthesis' in window) window.speechSynthesis.cancel();
    });
    el.assistantSend.addEventListener('click', () => sendAssistantMessage());
    el.assistantInput.addEventListener('input', updateAssistantSuggestions);
    el.assistantClearPerson.addEventListener('click', clearAssistantEmployee);
    el.assistantInput.addEventListener('keydown', (event) => {
      const activeOptions = !el.assistantAssigneeOptions.classList.contains('hidden')
          ? el.assistantAssigneeOptions
          : !el.assistantEmployeeOptions.classList.contains('hidden') ? el.assistantEmployeeOptions : null;
      const optionButtons = activeOptions ? [...activeOptions.querySelectorAll('button[role="option"]')] : [];
      if (optionButtons.length && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
        event.preventDefault();
        setAssistantSuggestionActive(activeOptions, assistantSuggestionIndex + (event.key === 'ArrowDown' ? 1 : -1));
        return;
      }
      if (optionButtons.length && (event.key === 'Tab' || event.key === 'Enter')) {
        const selected = optionButtons[assistantSuggestionIndex] || optionButtons[0];
        if (selected) {
          event.preventDefault();
          selected.click();
          return;
        }
      }
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        sendAssistantMessage();
      }
    });
    el.convertDoneBtn.addEventListener('click', () => {
      if (state.ticket) convertToDone(state.ticket.id, el.convertDoneBtn);
    });
    el.printBtn.addEventListener('click', () => window.print());
    el.newTicketBtn.addEventListener('click', resetForm);

    // Initialize.
    loadCurrentUser().then(loadDashboard);
    loadPending();
    loadAssistantStatus();
    window.addEventListener('inventory:changed', () => loadInventorySummary().catch(() => {}));
    const initialView = new URLSearchParams(window.location.search).get('view');
    if (initialView === 'inventory') {
      window.location.replace('/inventory');
      return;
    }
    switchWorkspace(initialView === 'tasks' ? 'tasks' : 'tickets', false);
    try {
      const serviceDraft = sessionStorage.getItem('ost-service-ticket-draft');
      if (serviceDraft) {
        el.problemInput.value = serviceDraft;
        sessionStorage.removeItem('ost-service-ticket-draft');
        el.problemInput.dispatchEvent(new Event('input', { bubbles: true }));
      }
    } catch (_) { /* The ticket form remains available if browser storage is disabled. */ }
    refreshAssistantMicDevices();
    if (window.matchMedia('(pointer: fine)').matches) el.nameInput.focus();
  })();
