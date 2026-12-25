(() => {
    'use strict';
    const $ = (id) => document.getElementById(id);
    const number = (value) => new Intl.NumberFormat('en').format(value);
    let taskOwners = [];
    let taskAssignees = [];
    let currentUserRole = '';
    const directoryReady = Promise.all([
      window.serviceDeskDirectory?.user?.() || Promise.resolve(null),
      window.serviceDeskDirectory?.assignees?.() || Promise.resolve([]),
    ]).then(([user, names]) => {
      currentUserRole = String(user?.role || '').toLowerCase();
      taskOwners = Array.isArray(names) ? names : [];
      taskAssignees = [...taskOwners, 'Unassigned'];
    });
    const taskPageSize = 50;
    const taskDayFilter = $('taskDayFilter');
    const taskYearFilter = $('taskYearFilter');
    const taskMonthFilter = $('taskMonthFilter');
    const taskDaysFilter = $('taskDaysFilter');
    const taskPeriodFilter = $('taskPeriodFilter');
    const taskCustomDaysWrap = $('taskCustomDaysWrap');
    function todayInDhaka() {
      return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka' }).format(new Date());
    }
    function shiftCalendarDay(day, amount) {
      const [year, month, date] = day.split('-').map(Number);
      return new Date(Date.UTC(year, month - 1, date + amount)).toISOString().slice(0, 10);
    }
    function taskDateBounds() {
      let startDay;
      let untilDay;
      const days = taskPeriodFilter.value === 'custom' ? parseCustomDays(taskDaysFilter.value) : BigInt(Number(taskPeriodFilter.value) || 0);
      if (days !== null && days > 0n) {
        // Beyond this, every practical task date is already inside the range.
        if (days > 700000n) return {};
        const today = todayInDhaka();
        startDay = shiftCalendarDay(today, -(Number(days) - 1));
        untilDay = shiftCalendarDay(today, 1);
      } else if (taskDayFilter.value) {
        startDay = taskDayFilter.value;
        const next = new Date(`${startDay}T00:00:00+06:00`);
        next.setTime(next.getTime() + 24 * 60 * 60 * 1000);
        untilDay = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka' }).format(next);
      } else if (taskYearFilter.value) {
        const year = Number(taskYearFilter.value);
        if (!Number.isInteger(year) || year < 1900 || year > Number(taskYearFilter.max)) return {};
        const month = Number(taskMonthFilter.value) || 0;
        const firstMonth = month || 1;
        const endYear = month === 12 ? year + 1 : year;
        const endMonth = month === 0 ? 1 : month === 12 ? 1 : month + 1;
        startDay = `${year}-${String(firstMonth).padStart(2, '0')}-01`;
        untilDay = `${month === 0 ? year + 1 : endYear}-${String(endMonth).padStart(2, '0')}-01`;
      } else {
        return {};
      }
      const start = new Date(`${startDay}T00:00:00+06:00`);
      const until = new Date(`${untilDay}T00:00:00+06:00`);
      return { from: start.toISOString(), until: until.toISOString() };
    }
    function parseCustomDays(value) {
      const raw = String(value || '').trim();
      if (!/^\d+$/.test(raw)) return null;
      try { return BigInt(raw); } catch { return null; }
    }
    function taskDateLabel() {
      const days = taskPeriodFilter.value === 'custom' ? parseCustomDays(taskDaysFilter.value) : BigInt(Number(taskPeriodFilter.value) || 0);
      if (days !== null && days > 0n) return ` | Created in the last ${days.toString()} days`;
      if (taskPeriodFilter.value === 'custom') return ' | Enter a positive whole number of days';
      if (taskDayFilter.value) return ` | Created ${taskDayFilter.value}`;
      if (taskYearFilter.value && taskMonthFilter.value) return ` | Created month ${taskMonthFilter.value}, ${taskYearFilter.value}`;
      if (taskYearFilter.value) return ` | Created in ${taskYearFilter.value}`;
      return ' | All dates';
    }
    function loadTaskPeriod() {
      taskDayFilter.value = '';
      taskDaysFilter.value = '';
      taskPeriodFilter.value = '';
      taskCustomDaysWrap.classList.add('hidden');
      const currentYear = Number(todayInDhaka().slice(0, 4));
      const selectedYear = Number(taskYearFilter.value);
      if (taskYearFilter.value && (!Number.isInteger(selectedYear) || selectedYear < 1900 || selectedYear > currentYear)) {
        taskYearFilter.value = selectedYear > currentYear ? String(currentYear) : '';
      }
      const selectedMonth = Number(taskMonthFilter.value);
      if (taskMonthFilter.value && (!Number.isInteger(selectedMonth) || selectedMonth < 1 || selectedMonth > 12)) taskMonthFilter.value = '';
      if (taskMonthFilter.value && !taskYearFilter.value) taskYearFilter.value = String(currentYear);
      syncTaskDateControls();
      taskPage = 0;
      loadTasks();
    }
    function loadTaskDays() {
      const raw = taskDaysFilter.value.trim();
      const days = parseCustomDays(raw);
      if (raw && (days === null || days < 1n)) return;
      taskPeriodFilter.value = 'custom';
      taskCustomDaysWrap.classList.remove('hidden');
      taskDayFilter.value = '';
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      syncTaskDateControls();
      if (!raw) return;
      taskPage = 0;
      loadTasks();
    }
    function loadTaskPreset() {
      const custom = taskPeriodFilter.value === 'custom';
      taskCustomDaysWrap.classList.toggle('hidden', !custom);
      taskDayFilter.value = '';
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      if (custom && !taskDaysFilter.value) taskDaysFilter.value = '10';
      if (!custom) taskDaysFilter.value = '';
      syncTaskDateControls();
      taskPage = 0;
      loadTasks();
    }
    function syncTaskDateControls() {
      const today = todayInDhaka();
      taskDayFilter.max = today;
      taskYearFilter.max = today.slice(0, 4);
      $('taskPrevDay').disabled = !taskDayFilter.value;
      $('taskNextDay').disabled = !taskDayFilter.value || taskDayFilter.value >= today;
    }
    function setTaskDay(day) {
      const today = todayInDhaka();
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      taskDaysFilter.value = '';
      taskPeriodFilter.value = '';
      taskCustomDaysWrap.classList.add('hidden');
      taskDayFilter.value = day > today ? today : day;
      syncTaskDateControls();
      taskPage = 0;
      loadTasks();
    }
    function taskDisplayFields(task) {
      let createdBy = String(task.created_by || '').trim() || 'Not recorded';
      let description = String(task.description || '').trim();
      const knownCreator = [...taskOwners].sort((a, b) => b.length - a.length).find((name) => createdBy.toLocaleLowerCase().startsWith(name.toLocaleLowerCase()) && !/[\p{L}\p{N}]/u.test(createdBy.slice(name.length, name.length + 1)));
      if (knownCreator && createdBy.length > knownCreator.length) {
        let extra = createdBy.slice(knownCreator.length).trim().replace(/^['".,:;\s-]+/, '');
        extra = extra.replace(/^(?:er|r|'s|’s|\u098f\u09b0)\s+/i, '').replace(/\b(?:assign(?:ed|ee|ing)?|assing)\b.*$/i, '').trim();
        extra = extra.replace(/\b(?:assign|assing)(?:ed|ee|ing)?(?=[A-Z]).*$/, '').trim();
        if (extra) description = [extra, description].filter(Boolean).join(' ');
        createdBy = knownCreator;
      } else {
        const inline = createdBy.match(/^(.+?)(?:-er|\s+er|\s+r|'s|’s|[- ]\u098f\u09b0)\s*(.+)$/i);
        if (inline) {
          let extra = inline[2].trim().replace(/\b(?:assign(?:ed|ee|ing)?|assing)\b.*$/i, '').trim();
          if (inline[1].trim() && extra) {
            createdBy = inline[1].trim();
            description = [extra, description].filter(Boolean).join(' ');
          }
        }
      }
      return { createdBy, description };
    }
    let tasks = [];
    let activeTasks = [];
    let taskTotal = 0;
    let taskPage = 0;
    let taskSearchTimer = 0;
    let taskRequestSequence = 0;

    async function getJSON(path, options) {
      const response = await fetch(path, { cache: 'no-store', ...(options || {}) });
      let data = {};
      try { data = await response.json(); } catch (_) {}
      return { ok: response.ok, data };
    }

    async function getAllTasksByStatus(status) {
      const limit = 5000;
      const result = await getJSON('/api/tasks?' + new URLSearchParams({ status, limit: String(limit), offset: '0' }));
      if (!result.ok) return result;
      const items = Array.isArray(result.data.tasks) ? [...result.data.tasks] : [];
      const total = Number(result.data.total) || items.length;
      for (let offset = items.length; offset < total; offset += limit) {
        const page = await getJSON('/api/tasks?' + new URLSearchParams({ status, limit: String(limit), offset: String(offset) }));
        if (!page.ok) return page;
        const batch = Array.isArray(page.data.tasks) ? page.data.tasks : [];
        if (!batch.length) break;
        items.push(...batch);
      }
      return { ok: true, data: { tasks: items, total } };
    }

    function updateCounts(counts) {
      $('allCount').textContent = number(counts.all);
      $('pendingCount').textContent = number(counts.pending);
      $('progressCount').textContent = number(counts.in_progress);
      $('doneCount').textContent = number(counts.done);
    }

    function renderTasks() {
      const query = $('taskSearch').value.trim().toLocaleLowerCase();
      const status = $('taskStatusFilter').value;
      const visible = tasks.filter((task) => {
        const taskID = String(task.id);
        const taskNumber = 'tsk-' + taskID.padStart(6, '0');
        const haystack = [task.title, task.description, task.created_by, task.assigned_to, taskID, 'tsk-' + taskID, taskNumber].filter(Boolean).join(' ').toLocaleLowerCase();
        return (!query || haystack.includes(query)) && (!status || task.status === status);
      });
      const first = taskTotal === 0 ? 0 : taskPage * taskPageSize + 1;
      const last = Math.min(taskPage * taskPageSize + visible.length, taskTotal);
      $('taskSummary').textContent = `${number(first)}–${number(last)} / ${number(taskTotal)} tasks`;
      $('taskPageSummary').textContent = `Page ${number(taskPage + 1)} of ${number(Math.max(1, Math.ceil(taskTotal / taskPageSize)))}`;
      $('taskSummary').textContent += taskDateLabel();
      $('taskPrevPage').disabled = taskPage === 0;
      $('taskNextPage').disabled = (taskPage + 1) * taskPageSize >= taskTotal;
      $('taskRows').replaceChildren(...visible.map((task) => {
        const display = taskDisplayFields(task);
        const row = document.createElement('tr');
        const details = document.createElement('td'); details.className = 'max-w-2xl px-4 py-3 align-top';
        const problemBox = document.createElement('div'); problemBox.className = 'task-problem-box task-admin-problem-box';
        const problemLabel = document.createElement('span'); problemLabel.className = 'task-problem-label'; problemLabel.textContent = 'PROBLEM / TASK DETAILS';
        const problemText = document.createElement('p'); problemText.className = 'task-admin-problem-text'; problemText.textContent = display.description || 'No details';
        const metadata = document.createElement('div'); metadata.className = 'mt-2 flex flex-wrap gap-2';
        const priorityTag = document.createElement('span'); priorityTag.className = 'workspace-meta-chip'; priorityTag.dataset.workspaceMeta = 'priority'; priorityTag.textContent = 'Priority · ' + (task.priority || 'medium');
        const dueTag = document.createElement('span'); dueTag.className = 'workspace-meta-chip'; dueTag.dataset.workspaceMeta = 'due';
        const dueDate = task.due_date ? new Date(task.due_date + 'T00:00:00') : null;
        const isOverdue = dueDate && !Number.isNaN(dueDate.getTime()) && dueDate < new Date(new Date().toDateString()) && task.status !== 'done';
        dueTag.classList.toggle('workspace-meta-overdue', Boolean(isOverdue));
        dueTag.textContent = 'Due · ' + (task.due_date || 'No due date') + (isOverdue ? ' · Overdue' : '');
        metadata.append(priorityTag, dueTag);
        problemBox.append(problemLabel, problemText, metadata); details.append(problemBox);
        const givenByCell = document.createElement('td'); givenByCell.className = 'px-4 py-3 text-slate-700';
        const givenBy = document.createElement('span'); givenBy.textContent = display.createdBy;
        givenByCell.append(givenBy);
        const ownerCell = document.createElement('td'); ownerCell.className = 'px-4 py-3';
        const canAssign = currentUserRole === 'admin' || currentUserRole === 'manager';
        let owner;
        if (canAssign) {
          owner = document.createElement('select'); owner.className = 'max-w-56 rounded-lg border border-slate-300 bg-white px-2 py-2 text-xs';
          const names = [...taskAssignees];
          if (task.assigned_to && !names.includes(task.assigned_to)) names.unshift(task.assigned_to);
          names.forEach((name) => owner.append(new Option(name, name === 'Unassigned' ? '' : name)));
          owner.value = task.assigned_to || '';
          ownerCell.append(owner);
        } else {
          owner = document.createElement('span'); owner.className = 'text-sm text-slate-700';
          owner.textContent = task.assigned_to || 'Unassigned';
          ownerCell.append(owner);
        }
        const statusCell = document.createElement('td'); statusCell.className = 'px-4 py-3';
        const taskStatus = document.createElement('select'); taskStatus.className = 'rounded-lg border border-slate-300 bg-white px-2 py-2 text-xs';
        [['pending', 'Pending'], ['in_progress', 'In progress'], ['done', 'Done']].forEach(([value, label]) => taskStatus.append(new Option(label, value)));
        taskStatus.value = task.status || 'pending'; statusCell.append(taskStatus);
        const actionCell = document.createElement('td'); actionCell.className = 'px-4 py-3';
        const actions = document.createElement('div'); actions.className = 'flex flex-wrap items-center gap-2';
        const save = document.createElement('button'); save.type = 'button'; save.className = 'rounded-lg bg-violet-700 px-3 py-2 text-xs font-bold text-white hover:bg-violet-800'; save.textContent = 'Save';
        save.addEventListener('click', async () => {
          save.disabled = true; save.textContent = 'Saving…'; $('taskAdminError').classList.add('hidden');
          try {
            const changes = { description: display.description, status: taskStatus.value };
            if (canAssign) changes.assigned_to = owner.value;
            const result = await getJSON('/api/tasks/' + encodeURIComponent(task.id), { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(changes) });
            if (!result.ok) throw new Error(result.data.error || 'Task update failed.');
            window.dispatchEvent(new Event('work-notifications:refresh'));
            await loadTasks();
          } catch (error) {
            save.disabled = false; save.textContent = 'Retry'; $('taskAdminError').textContent = error.message || 'Task update failed.'; $('taskAdminError').classList.remove('hidden');
          }
        });
        const history = document.createElement('button'); history.type = 'button'; history.className = 'rounded-lg border border-indigo-200 bg-white px-3 py-2 text-xs font-bold text-indigo-700 hover:bg-indigo-50'; history.textContent = 'History';
        history.dataset.workActivity = 'task'; history.dataset.workId = String(task.id); history.dataset.workTitle = 'TSK-' + String(task.id).padStart(6, '0');
        actions.append(save, history); actionCell.append(actions); row.append(details, givenByCell, ownerCell, statusCell, actionCell);
        const taskColumnLabels = [...document.querySelectorAll('#taskAdminTable thead th')].map((header) => header.textContent.trim());
        row.querySelectorAll('td').forEach((column, index) => { column.dataset.label = taskColumnLabels[index] || ''; });
        return row;
      }));
      $('taskEmpty').classList.toggle('hidden', visible.length > 0);
      const hasFilters = Boolean(query || status || taskDayFilter.value || taskYearFilter.value || taskMonthFilter.value || taskDaysFilter.value || taskPeriodFilter.value);
      $('taskAdminClearFilters').classList.toggle('hidden', !hasFilters);
      if (!visible.length) $('taskEmpty').textContent = hasFilters
        ? 'No tasks match these filters. Clear filters or try another search.'
        : 'No tasks have been created yet. Create one from the task board.';
      const boardItems = [...new Map([...activeTasks, ...visible].map((task) => [String(task.id), task])).values()];
      window.dispatchEvent(new CustomEvent('workspace:data', { detail: { type: 'task', items: visible, boardItems } }));
    }

    async function loadTasks() {
      const sequence = ++taskRequestSequence;
      await directoryReady;
      if (sequence !== taskRequestSequence) return;
      window.dispatchEvent(new CustomEvent('workspace:loading', { detail: { type: 'task', loading: true } }));
      const button = $('taskAdminRefresh'); button.disabled = true; button.textContent = 'Loading…'; $('taskAdminError').classList.add('hidden');
      $('taskPrevPage').disabled = true; $('taskNextPage').disabled = true;
      try {
        const dateBounds = taskDateBounds();
        const params = new URLSearchParams({ limit: String(taskPageSize), offset: String(taskPage * taskPageSize), ...dateBounds });
        if ($('taskStatusFilter').value) params.set('status', $('taskStatusFilter').value);
        if ($('taskSearch').value.trim()) params.set('q', $('taskSearch').value.trim());
        const statusURLs = ['pending', 'in_progress', 'done'].map((status) => {
          const statusParams = new URLSearchParams({ status, limit: '1', ...dateBounds });
          return getJSON('/api/tasks?' + statusParams.toString());
        });
        const openURLs = ['pending', 'in_progress'].map((status) => getAllTasksByStatus(status));
        const overallParams = new URLSearchParams({ limit: '1', ...dateBounds });
        const [result, ...counts] = await Promise.all([getJSON('/api/tasks?' + params.toString()), getJSON('/api/tasks?' + overallParams.toString()), ...statusURLs, ...openURLs]);
        if (sequence !== taskRequestSequence) return;
        if (!result.ok) throw new Error(result.data.error || 'Tasks could not be loaded.');
        const failedCount = counts.find((item) => !item.ok);
        if (failedCount) throw new Error(failedCount.data.error || 'Task status totals could not be loaded.');
        tasks = Array.isArray(result.data.tasks) ? result.data.tasks : [];
        taskTotal = Number(result.data.total) || tasks.length;
        if (taskPage > 0 && taskPage * taskPageSize >= taskTotal) {
          taskPage = Math.max(0, Math.ceil(taskTotal / taskPageSize) - 1);
          return loadTasks();
        }
        const overall = Number(counts[0].data.total) || 0;
        const pendingTasks = Array.isArray(counts[4].data.tasks) ? counts[4].data.tasks : [];
        const inProgressTasks = Array.isArray(counts[5].data.tasks) ? counts[5].data.tasks : [];
        activeTasks = [...pendingTasks, ...inProgressTasks];
        updateCounts({ all: overall, pending: Number(counts[1].data.total) || 0, in_progress: Number(counts[2].data.total) || 0, done: Number(counts[3].data.total) || 0 });
        renderTasks();
      } catch (error) {
        if (sequence !== taskRequestSequence) return;
        $('taskAdminError').textContent = error.message || 'Tasks could not be loaded.'; $('taskAdminError').classList.remove('hidden');
      } finally {
        if (sequence === taskRequestSequence) {
          window.dispatchEvent(new CustomEvent('workspace:loading', { detail: { type: 'task', loading: false } }));
          button.disabled = false; button.textContent = '↻ Refresh';
        }
      }
    }

    $('taskSearch').addEventListener('input', () => {
      clearTimeout(taskSearchTimer);
      taskSearchTimer = setTimeout(() => { taskPage = 0; loadTasks(); }, 250);
    });
    $('taskStatusFilter').addEventListener('change', () => { taskPage = 0; loadTasks(); });
    taskDayFilter.addEventListener('change', () => {
      const today = todayInDhaka();
      if (taskDayFilter.value > today) taskDayFilter.value = today;
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      taskDaysFilter.value = '';
      taskPeriodFilter.value = '';
      taskCustomDaysWrap.classList.add('hidden');
      syncTaskDateControls();
      taskPage = 0;
      loadTasks();
    });
    taskYearFilter.addEventListener('change', loadTaskPeriod);
    taskMonthFilter.addEventListener('change', loadTaskPeriod);
    taskDaysFilter.addEventListener('change', loadTaskDays);
    taskPeriodFilter.addEventListener('change', loadTaskPreset);
    $('taskPrevDay').addEventListener('click', () => setTaskDay(shiftCalendarDay(taskDayFilter.value || todayInDhaka(), -1)));
    $('taskNextDay').addEventListener('click', () => {
      const nextDay = shiftCalendarDay(taskDayFilter.value || todayInDhaka(), 1);
      if (nextDay <= todayInDhaka()) setTaskDay(nextDay);
    });
    $('taskToday').addEventListener('click', () => setTaskDay(todayInDhaka()));
    $('taskAllDates').addEventListener('click', () => {
      taskDayFilter.value = '';
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      taskDaysFilter.value = '';
      taskPeriodFilter.value = '';
      taskCustomDaysWrap.classList.add('hidden');
      syncTaskDateControls();
      taskPage = 0;
      loadTasks();
    });
    $('taskAdminClearFilters').addEventListener('click', () => {
      $('taskSearch').value = '';
      $('taskStatusFilter').value = '';
      taskDayFilter.value = '';
      taskYearFilter.value = '';
      taskMonthFilter.value = '';
      taskDaysFilter.value = '';
      taskPeriodFilter.value = '';
      taskCustomDaysWrap.classList.add('hidden');
      syncTaskDateControls();
      taskPage = 0; loadTasks();
      $('taskSearch').focus();
    });
    $('taskAdminRefresh').addEventListener('click', loadTasks);
    $('taskPrevPage').addEventListener('click', () => { if (taskPage > 0) { taskPage--; loadTasks(); } });
    $('taskNextPage').addEventListener('click', () => { if ((taskPage + 1) * taskPageSize < taskTotal) { taskPage++; loadTasks(); } });
    $('taskExportCSV').addEventListener('click', exportTasksCSV);
    const initialParams = new URLSearchParams(location.search);
    const requestedDay = initialParams.get('day');
    const requestedQuery = initialParams.get('q');
    taskDayFilter.value = requestedDay && /^\d{4}-\d{2}-\d{2}$/.test(requestedDay) && requestedDay <= todayInDhaka() ? requestedDay : '';
    if (requestedQuery) $('taskSearch').value = requestedQuery;
    syncTaskDateControls();
    loadTasks();

    async function exportTasksCSV() {
      const params = new URLSearchParams();
      Object.entries(taskDateBounds()).forEach(([key, value]) => params.set(key, value));
      if ($('taskStatusFilter').value) params.set('status', $('taskStatusFilter').value);
      if ($('taskSearch').value.trim()) params.set('q', $('taskSearch').value.trim());
      const button = $('taskExportCSV');
      button.disabled = true; button.textContent = 'Preparing…';
      $('taskAdminError').classList.add('hidden');
      try {
        const response = await fetch('/api/tasks/export.csv?' + params.toString(), { cache: 'no-store' });
        if (!response.ok) {
          const data = await response.json().catch(() => ({}));
          throw new Error(data.error || 'Task export failed.');
        }
        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        const disposition = response.headers.get('Content-Disposition') || '';
        const filename = disposition.match(/filename="([^"]+)"/);
        link.href = url; link.download = filename ? filename[1] : 'tasks-export.csv';
        document.body.append(link); link.click(); link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      } catch (error) {
        $('taskAdminError').textContent = error.message || 'Task export failed.';
        $('taskAdminError').classList.remove('hidden');
      } finally {
        button.disabled = false; button.textContent = 'Export CSV';
      }
    }
  })();
