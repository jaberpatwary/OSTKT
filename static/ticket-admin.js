(() => {
    'use strict';
    const $ = (id) => document.getElementById(id);
    const rows = $('ticketRows');
    const filter = $('statusFilter');
    const search = $('searchInput');
    const refresh = $('refreshBtn');
    const dayFilter = $('ticketDayFilter');
    const yearFilter = $('ticketYearFilter');
    const monthFilter = $('ticketMonthFilter');
    const daysFilter = $('ticketDaysFilter');
    const periodFilter = $('ticketPeriodFilter');
    const customDaysWrap = $('ticketCustomDaysWrap');
    const dateScopeToggle = $('ticketDateScopeToggle');
    const exportButton = $('ticketExportCSV');
    const pageSize = 50;
    let currentUserRole = '';
    let activeAssignees = [];
    const directoryReady = Promise.all([
      window.serviceDeskDirectory?.user?.() || Promise.resolve(null),
      window.serviceDeskDirectory?.assignees?.() || Promise.resolve([]),
    ]).then(([user, names]) => {
      currentUserRole = String(user?.role || '').toLowerCase();
      activeAssignees = Array.isArray(names) ? names : [];
    });
    const number = (value) => new Intl.NumberFormat('en').format(value);
    function todayInDhaka() {
      return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka' }).format(new Date());
    }
    function shiftCalendarDay(day, amount) {
      const [year, month, date] = day.split('-').map(Number);
      return new Date(Date.UTC(year, month - 1, date + amount)).toISOString().slice(0, 10);
    }
    function syncTicketDateControls() {
      const today = todayInDhaka();
      dayFilter.max = today;
      yearFilter.max = today.slice(0, 4);
      $('ticketPrevDay').disabled = !dayFilter.value;
      $('ticketNextDay').disabled = !dayFilter.value || dayFilter.value >= today;
      dateScopeToggle.textContent = 'Today';
      dateScopeToggle.setAttribute('aria-label', 'Return to today');
    }
    function setTicketDay(day) {
      yearFilter.value = '';
      monthFilter.value = '';
      daysFilter.value = '';
      periodFilter.value = '';
      customDaysWrap.classList.add('hidden');
      dayFilter.value = day;
      syncTicketDateControls();
      ticketPage = 0;
      loadTickets();
    }
    function ticketDateBounds() {
      let startDay;
      let untilDay;
      const days = periodFilter.value === 'custom' ? parseCustomDays(daysFilter.value) : BigInt(Number(periodFilter.value) || 0);
      if (days !== null && days > 0n) {
        // Beyond this, every practical ticket date is already inside the range.
        if (days > 700000n) return {};
        const today = todayInDhaka();
        startDay = shiftCalendarDay(today, -(Number(days) - 1));
        untilDay = shiftCalendarDay(today, 1);
      } else if (dayFilter.value) {
        startDay = dayFilter.value;
        const next = new Date(`${startDay}T00:00:00+06:00`);
        next.setTime(next.getTime() + 24 * 60 * 60 * 1000);
        untilDay = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka' }).format(next);
      } else if (yearFilter.value) {
        const year = Number(yearFilter.value);
        if (!Number.isInteger(year) || year < 1900 || year > Number(yearFilter.max)) return {};
        const month = Number(monthFilter.value) || 0;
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
    function ticketDateQuery() {
      const bounds = ticketDateBounds();
      if (!bounds.from) return '';
      const params = new URLSearchParams(bounds);
      return '&' + params.toString();
    }
    function ticketDateLabel() {
      const days = periodFilter.value === 'custom' ? parseCustomDays(daysFilter.value) : BigInt(Number(periodFilter.value) || 0);
      if (days !== null && days > 0n) return ' | Created in the last ' + days.toString() + ' days';
      if (periodFilter.value === 'custom') return ' | Enter a positive whole number of days';
      if (dayFilter.value) return ' | Created ' + dayFilter.value;
      if (yearFilter.value && monthFilter.value) return ' | Created month ' + monthFilter.value + ', ' + yearFilter.value;
      if (yearFilter.value) return ' | Created in ' + yearFilter.value;
      return ' | All dates';
    }
    function loadTicketPeriod() {
      dayFilter.value = '';
      daysFilter.value = '';
      periodFilter.value = '';
      customDaysWrap.classList.add('hidden');
      const currentYear = Number(todayInDhaka().slice(0, 4));
      const selectedYear = Number(yearFilter.value);
      if (yearFilter.value && (!Number.isInteger(selectedYear) || selectedYear < 1900 || selectedYear > currentYear)) {
        yearFilter.value = selectedYear > currentYear ? String(currentYear) : '';
      }
      const selectedMonth = Number(monthFilter.value);
      if (monthFilter.value && (!Number.isInteger(selectedMonth) || selectedMonth < 1 || selectedMonth > 12)) monthFilter.value = '';
      if (monthFilter.value && !yearFilter.value) yearFilter.value = String(currentYear);
      syncTicketDateControls();
      ticketPage = 0;
      loadTickets();
    }
    function loadTicketDays() {
      const raw = daysFilter.value.trim();
      const days = parseCustomDays(raw);
      if (raw && (days === null || days < 1n)) return;
      periodFilter.value = 'custom';
      customDaysWrap.classList.remove('hidden');
      dayFilter.value = '';
      yearFilter.value = '';
      monthFilter.value = '';
      syncTicketDateControls();
      if (!raw) return;
      ticketPage = 0;
      loadTickets();
    }
    function loadTicketPreset() {
      const custom = periodFilter.value === 'custom';
      customDaysWrap.classList.toggle('hidden', !custom);
      dayFilter.value = '';
      yearFilter.value = '';
      monthFilter.value = '';
      if (custom && !daysFilter.value) daysFilter.value = '10';
      if (!custom) daysFilter.value = '';
      syncTicketDateControls();
      ticketPage = 0;
      loadTickets();
    }
    const workloadRoot = $('assigneeWorkload');
    const dateFmt = new Intl.DateTimeFormat('en-GB', {
      day: 'numeric', month: 'short', year: 'numeric',
      hour: 'numeric', minute: '2-digit', timeZone: 'Asia/Dhaka'
    });
    let tickets = [];
    let activeTickets = [];
    let ticketTotal = 0;
    let ticketPage = 0;
    let requestSequence = 0;
    let ticketSearchTimer = 0;

    async function getJSON(path, options) {
      const response = await fetch(path, { cache: 'no-store', ...(options || {}) });
      let data = {};
      try { data = await response.json(); } catch (_) {}
      return { ok: response.ok, status: response.status, data };
    }

    async function getAllTicketsByStatus(status) {
      const limit = 5000;
      const result = await getJSON('/api/tickets?' + new URLSearchParams({ status, limit: String(limit), offset: '0' }));
      if (!result.ok) return result;
      const items = Array.isArray(result.data.tickets) ? [...result.data.tickets] : [];
      const total = Number(result.data.total) || items.length;
      for (let offset = items.length; offset < total; offset += limit) {
        const page = await getJSON('/api/tickets?' + new URLSearchParams({ status, limit: String(limit), offset: String(offset) }));
        if (!page.ok) return page;
        const batch = Array.isArray(page.data.tickets) ? page.data.tickets : [];
        if (!batch.length) break;
        items.push(...batch);
      }
      return { ok: true, status: result.status, data: { tickets: items, total } };
    }

    function cell(text, className) {
      const td = document.createElement('td');
      td.className = className || 'px-4 py-3';
      td.textContent = text == null || text === '' ? '—' : String(text);
      return td;
    }

    function renderAssigneeWorkload(pendingTickets) {
      const groups = new Map();
      pendingTickets.forEach((ticket) => {
        const name = (ticket.assigned_to || '').trim() || 'Unassigned';
        if (!groups.has(name)) groups.set(name, []);
        groups.get(name).push(ticket);
      });
      const sorted = [...groups.entries()].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0]));
      workloadRoot.replaceChildren(...sorted.map(([assignee, assignedTickets]) => {
        const card = document.createElement('details');
        card.className = 'overflow-hidden rounded-xl border border-slate-200 bg-slate-50';
        const summary = document.createElement('summary');
        summary.className = 'flex cursor-pointer list-none items-center justify-between gap-2 px-3 py-3 hover:bg-slate-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-cyan-500';
        const name = document.createElement('span'); name.className = 'truncate text-sm font-semibold text-slate-800'; name.textContent = assignee;
        const count = document.createElement('span'); count.className = 'shrink-0 rounded-full bg-amber-100 px-2.5 py-1 text-xs font-bold text-amber-800'; count.textContent = number(assignedTickets.length) + ' Pending ▾'; count.title = 'Click to view these pending tickets';
        summary.append(name, count);
        const list = document.createElement('ul'); list.className = 'divide-y divide-slate-200 border-t border-slate-200 bg-white';
        assignedTickets.forEach((ticket) => {
          const item = document.createElement('li'); item.className = 'flex items-start justify-between gap-3 p-3';
          const info = document.createElement('div'); info.className = 'min-w-0';
          const employee = document.createElement('p'); employee.className = 'truncate text-sm font-semibold text-slate-800'; employee.textContent = ticket.employee?.Name || '—';
          const created = new Date(ticket.created_at);
          const createdLabel = Number.isNaN(created.getTime()) ? '—' : dateFmt.format(created);
          const problem = document.createElement('p'); problem.className = 'mt-0.5 line-clamp-2 text-xs text-slate-500'; problem.textContent = (ticket.ticket_number || '') + ' · ' + createdLabel + ' · ' + (ticket.problem || 'No description');
          const creator = document.createElement('p'); creator.className = 'mt-0.5 truncate text-xs text-slate-500'; creator.textContent = 'Created by: ' + (ticket.created_by || 'Not recorded');
          info.append(employee, problem, creator);
          const button = document.createElement('button'); button.type = 'button'; button.className = 'shrink-0 rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-60'; button.textContent = 'Mark done';
          button.addEventListener('click', () => markDone(ticket, button));
          item.append(info, button); list.append(item);
        });
        card.append(summary, list);
        return card;
      }));
      $('workloadTotal').textContent = number(pendingTickets.length) + ' Pending';
      $('workloadEmpty').classList.toggle('hidden', pendingTickets.length > 0);
    }

    function render() {
      const query = search.value.trim().toLocaleLowerCase();
      const status = filter.value;
      const visible = tickets.filter((ticket) => {
        const employee = ticket.employee || {};
        const matchesStatus = !status || ticket.status === status;
        const haystack = [ticket.ticket_number, employee.Name, employee.EmployeeID, employee.Department, ticket.problem, ticket.priority, ticket.asset_tag, ticket.assigned_to, ticket.created_by]
          .filter(Boolean).join(' ').toLocaleLowerCase();
        return matchesStatus && (!query || haystack.includes(query));
      });
      rows.replaceChildren();
      for (const ticket of visible) {
        const employee = ticket.employee || {};
        const row = document.createElement('tr');
        row.className = 'hover:bg-slate-50';
        const ticketCell = cell(ticket.ticket_number, 'whitespace-nowrap px-4 py-3 font-mono text-xs font-semibold text-blue-700');
        const employeeCell = document.createElement('td');
        employeeCell.className = 'px-4 py-3';
        const name = document.createElement('p');
        name.className = 'font-semibold text-slate-800';
        name.textContent = employee.Name || '—';
        const id = document.createElement('p');
        id.className = 'mt-0.5 text-xs text-slate-500';
        id.textContent = employee.EmployeeID ? 'ID: ' + employee.EmployeeID : '';
        employeeCell.append(name, id);
        const problemCell = cell(ticket.problem, 'max-w-[320px] whitespace-pre-wrap break-words px-4 py-3 text-slate-600');
        const assetCell = cell(ticket.asset_tag || '—', 'px-4 py-3 font-mono text-xs text-slate-600');
        const created = new Date(ticket.created_at);
        const date = Number.isNaN(created.getTime()) ? '—' : dateFmt.format(created);
        const priorityCell = document.createElement('td');
        priorityCell.className = 'min-w-[150px] px-4 py-3';
        const prioritySelect = document.createElement('select');
        prioritySelect.setAttribute('aria-label', (employee.Name || ticket.ticket_number || 'Ticket') + ' priority');
        prioritySelect.className = 'priority-select priority-' + (ticket.priority || 'medium');
        prioritySelect.disabled = !!ticket.sla_paused;
        if (ticket.sla_paused) prioritySelect.title = 'Resume SLA before changing priority';
        [['urgent', 'Urgent'], ['high', 'High'], ['medium', 'Medium'], ['low', 'Low']].forEach(([value, label]) => {
          const option = document.createElement('option'); option.value = value; option.textContent = label; prioritySelect.append(option);
        });
        prioritySelect.value = ticket.priority || 'medium';
        prioritySelect.addEventListener('change', () => savePriority(ticket, prioritySelect));
        const dueAt = new Date(ticket.sla_due_at || (created.getTime() + 24 * 60 * 60 * 1000));
        const dueLabel = document.createElement('p');
        dueLabel.className = 'mt-1 text-xs font-medium';
        if (ticket.status === 'done') {
          dueLabel.classList.add('text-emerald-700'); dueLabel.textContent = 'Done';
        } else if (ticket.sla_paused) {
          dueLabel.classList.add('text-slate-500'); dueLabel.textContent = 'SLA paused · waiting';
        } else if (!Number.isNaN(dueAt.getTime()) && dueAt.getTime() < Date.now()) {
          dueLabel.classList.add('text-rose-700'); dueLabel.textContent = 'Overdue · ' + dateFmt.format(dueAt);
        } else if (!Number.isNaN(dueAt.getTime()) && dueAt.getTime() < Date.now() + 4 * 60 * 60 * 1000) {
          dueLabel.classList.add('text-orange-700'); dueLabel.textContent = 'Due soon · ' + dateFmt.format(dueAt);
        } else {
          dueLabel.classList.add('text-slate-500'); dueLabel.textContent = Number.isNaN(dueAt.getTime()) ? 'SLA not set' : 'Due · ' + dateFmt.format(dueAt);
        }
        priorityCell.append(prioritySelect, dueLabel);
        if (ticket.status !== 'done') {
          const pauseButton = document.createElement('button');
          pauseButton.type = 'button';
          pauseButton.className = 'mt-1 rounded-lg border border-slate-300 px-2 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-50';
          pauseButton.textContent = ticket.sla_paused ? 'Resume SLA' : 'Pause · waiting';
          pauseButton.title = ticket.sla_paused ? 'Resume response target countdown' : 'Pause while waiting for the requester';
          pauseButton.addEventListener('click', () => toggleTicketSLA(ticket, pauseButton));
          priorityCell.append(pauseButton);
        }
        const statusCell = document.createElement('td');
        statusCell.className = 'px-4 py-3';
        const done = ticket.status === 'done';
        const statusSelect = document.createElement('select');
        statusSelect.setAttribute('aria-label', (employee.Name || ticket.ticket_number || 'Ticket') + ' status');
        statusSelect.className = 'task-status-select status-' + (ticket.status || 'pending');
        [['pending', 'Pending'], ['in_progress', 'In progress'], ['done', 'Done']].forEach(([value, label]) => {
          const option = document.createElement('option'); option.value = value; option.textContent = label; statusSelect.append(option);
        });
        statusSelect.value = ticket.status || 'pending';
        statusSelect.addEventListener('change', () => saveTicketStatus(ticket, statusSelect));
        statusCell.append(statusSelect);
        const actionCell = document.createElement('td');
        actionCell.className = 'px-4 py-3 text-right';
        if (!done) {
          const button = document.createElement('button');
          button.type = 'button';
          button.className = 'rounded-lg bg-emerald-600 px-3 py-1.5 font-semibold text-white hover:bg-emerald-700 disabled:opacity-60';
          button.textContent = 'Mark done';
          button.addEventListener('click', () => markDone(ticket, button));
          actionCell.append(button);
        }
        const historyButton = document.createElement('button');
        historyButton.type = 'button';
        historyButton.className = 'mt-1 rounded-lg border border-indigo-200 bg-white px-3 py-1.5 text-xs font-bold text-indigo-700 hover:bg-indigo-50';
        historyButton.textContent = 'History';
        historyButton.dataset.workActivity = 'ticket';
        historyButton.dataset.workId = String(ticket.id);
        historyButton.dataset.workTitle = ticket.ticket_number || 'Ticket history';
        actionCell.append(historyButton);
        const assigneeCell = document.createElement('td');
        assigneeCell.className = 'px-4 py-3';
        const assignment = document.createElement('div');
        assignment.className = 'ticket-assignee-editor flex min-w-0 flex-col items-stretch gap-2';
        const assigneeName = document.createElement('span');
        assigneeName.className = 'ticket-assignee-name block min-w-0 break-words text-xs font-semibold text-slate-700';
        assigneeName.textContent = ticket.assigned_to || 'Unassigned';
        assigneeName.hidden = !ticket.assigned_to;
        const canAssign = currentUserRole === 'admin' || currentUserRole === 'manager';
        if (canAssign) {
          const assigneeInput = document.createElement('select');
          const unassignedOption = new Option('Unassigned', '');
          assigneeInput.append(unassignedOption);
          const assignees = [...activeAssignees];
          if (ticket.assigned_to && !assignees.includes(ticket.assigned_to)) assignees.unshift(ticket.assigned_to);
          assignees.forEach((person) => assigneeInput.append(new Option(person, person)));
          assigneeInput.value = ticket.assigned_to || '';
          assigneeInput.setAttribute('aria-label', (employee.Name || 'Ticket') + ' assignee');
          assigneeInput.className = 'min-w-0 w-full shrink-0 rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200';
          const assignButton = document.createElement('button');
          assignButton.type = 'button';
          assignButton.className = 'shrink-0 rounded-lg bg-blue-600 px-3 py-2 text-xs font-semibold text-white hover:bg-blue-700 disabled:opacity-60';
          assignButton.textContent = ticket.assigned_to ? 'Update' : 'Assign';
          assignButton.addEventListener('click', () => saveAssignment(ticket, assigneeInput.value, assignButton));
          assigneeInput.addEventListener('change', () => {
            assigneeName.textContent = assigneeInput.value || 'Unassigned';
            assigneeName.hidden = !assigneeInput.value;
          });
          assignment.append(assigneeInput, assignButton);
          if (ticket.assigned_to) {
            const clearButton = document.createElement('button');
            clearButton.type = 'button';
            clearButton.className = 'mt-1 rounded-md px-2 py-1 text-xs font-medium text-slate-500 hover:bg-slate-100 hover:text-slate-800';
            clearButton.textContent = 'Clear assignment';
            clearButton.addEventListener('click', () => saveAssignment(ticket, '', clearButton));
            assigneeCell.append(assigneeName, assignment, clearButton);
          } else {
            assigneeCell.append(assigneeName, assignment);
          }
        } else {
          assigneeName.hidden = false;
          assigneeCell.append(assigneeName);
        }
        const creatorCell = cell(ticket.created_by || 'Not recorded', 'px-4 py-3 text-slate-600');
        row.append(ticketCell, employeeCell, cell(employee.Department), problemCell, assetCell, priorityCell, assigneeCell, creatorCell, cell(date), statusCell, actionCell);
        const ticketColumnLabels = [...document.querySelectorAll('#ticketAdminTable thead th')].map((header) => header.textContent.trim());
        row.querySelectorAll('td').forEach((column, index) => { column.dataset.label = ticketColumnLabels[index] || ''; });
        rows.append(row);
      }
      $('emptyState').classList.toggle('hidden', visible.length !== 0);
      const dateScope = ticketDateLabel();
      const first = ticketTotal === 0 ? 0 : ticketPage * pageSize + 1;
      const last = Math.min(ticketPage * pageSize + visible.length, ticketTotal);
      $('listSummary').textContent = `${number(first)}–${number(last)} / ${number(ticketTotal)} tickets${dateScope}`;
      $('ticketPageSummary').textContent = `Page ${number(ticketPage + 1)} of ${number(Math.max(1, Math.ceil(ticketTotal / pageSize)))}`;
      $('ticketPrevPage').disabled = ticketPage === 0;
      $('ticketNextPage').disabled = (ticketPage + 1) * pageSize >= ticketTotal;
      const boardItems = [...new Map([...activeTickets, ...visible].map((ticket) => [String(ticket.id), ticket])).values()];
      window.dispatchEvent(new CustomEvent('workspace:data', { detail: { type: 'ticket', items: visible, boardItems } }));
    }

    async function loadTickets() {
      const sequence = ++requestSequence;
      await directoryReady;
      if (sequence !== requestSequence) return;
      window.dispatchEvent(new CustomEvent('workspace:loading', { detail: { type: 'ticket', loading: true } }));
      refresh.disabled = true;
      refresh.textContent = 'Loading…';
      $('ticketPrevPage').disabled = true;
      $('ticketNextPage').disabled = true;
      $('errorBox').classList.add('hidden');
      try {
        const pageParams = new URLSearchParams({ limit: String(pageSize), offset: String(ticketPage * pageSize) });
        if (filter.value) pageParams.set('status', filter.value);
        if (search.value.trim()) pageParams.set('q', search.value.trim());
        const [all, pendingCount, inProgressCount, done, page, pendingAll, inProgressAll] = await Promise.all([
          getJSON('/api/tickets?limit=1' + ticketDateQuery()),
          getJSON('/api/tickets?status=pending&limit=1' + ticketDateQuery()),
          getJSON('/api/tickets?status=in_progress&limit=1' + ticketDateQuery()),
          getJSON('/api/tickets?status=done&limit=1' + ticketDateQuery()),
          getJSON('/api/tickets?' + pageParams.toString() + ticketDateQuery()),
          getAllTicketsByStatus('pending'),
          getAllTicketsByStatus('in_progress'),
        ]);
        if (sequence !== requestSequence) return;
        const failure = [all, pendingCount, inProgressCount, done, page, pendingAll, inProgressAll].find((result) => !result.ok);
        if (failure) {
          $('errorBox').textContent = failure.status === 401
            ? 'Sign in to view the admin panel.'
            : (failure.data.error || 'Could not load the ticket list.');
          $('errorBox').classList.remove('hidden');
          tickets = []; ticketTotal = 0;
          activeTickets = [];
          render();
          return;
        }
        const pageTotal = Number(page.data.total) || 0;
        if (ticketPage > 0 && ticketPage * pageSize >= pageTotal) {
          ticketPage = Math.max(0, Math.ceil(pageTotal / pageSize) - 1);
          return loadTickets();
        }
        tickets = Array.isArray(page.data.tickets) ? page.data.tickets : [];
        ticketTotal = pageTotal;
        const pendingTickets = Array.isArray(pendingAll.data.tickets) ? pendingAll.data.tickets : [];
        const inProgressTickets = Array.isArray(inProgressAll.data.tickets) ? inProgressAll.data.tickets : [];
        activeTickets = [...pendingTickets, ...inProgressTickets];
        $('totalCount').textContent = number(all.data.total ?? tickets.length);
        $('pendingCount').textContent = number(pendingCount.data.total ?? 0);
        $('inProgressCount').textContent = number(inProgressCount.data.total ?? 0);
        $('doneCount').textContent = number(done.data.total ?? 0);
        const now = Date.now();
        const bounds = ticketDateBounds();
        const scopedActiveTickets = activeTickets.filter((ticket) => {
          if (!bounds.from) return true;
          const createdAt = new Date(ticket.created_at).getTime();
          return createdAt >= new Date(bounds.from).getTime() && createdAt < new Date(bounds.until).getTime();
        });
        const openSLAs = scopedActiveTickets.map((ticket) => new Date(ticket.sla_due_at || (new Date(ticket.created_at).getTime() + 24 * 60 * 60 * 1000)).getTime());
        $('slaOverdueCount').textContent = number(openSLAs.filter((due) => Number.isFinite(due) && due < now).length);
        $('slaDueSoonCount').textContent = number(openSLAs.filter((due) => Number.isFinite(due) && due >= now && due < now + 4 * 60 * 60 * 1000).length);
        renderAssigneeWorkload(pendingTickets);
        render();
      } catch (_) {
        if (sequence !== requestSequence) return;
        $('errorBox').textContent = 'Could not connect to the server. Check that it is running.';
        $('errorBox').classList.remove('hidden');
      } finally {
        if (sequence === requestSequence) {
          window.dispatchEvent(new CustomEvent('workspace:loading', { detail: { type: 'ticket', loading: false } }));
          refresh.disabled = false;
          refresh.textContent = '↻ Refresh';
        }
      }
    }

    async function exportTicketsCSV() {
      const params = new URLSearchParams();
      if (filter.value) params.set('status', filter.value);
      if (search.value.trim()) params.set('q', search.value.trim());
      Object.entries(ticketDateBounds()).forEach(([key, value]) => params.set(key, value));
      exportButton.disabled = true;
      exportButton.textContent = 'Preparing…';
      $('errorBox').classList.add('hidden');
      try {
        const response = await fetch('/api/tickets/export.csv?' + params.toString(), { cache: 'no-store' });
        if (!response.ok) {
          const data = await response.json().catch(() => ({}));
          throw new Error(data.error || 'Ticket export failed.');
        }
        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        const disposition = response.headers.get('Content-Disposition') || '';
        const filename = disposition.match(/filename="([^"]+)"/);
        link.href = url;
        link.download = filename ? filename[1] : 'tickets-export.csv';
        document.body.append(link); link.click(); link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      } catch (error) {
        $('errorBox').textContent = error.message || 'Ticket export failed.';
        $('errorBox').classList.remove('hidden');
      } finally {
        exportButton.disabled = false;
        exportButton.textContent = 'Export CSV';
      }
    }

    async function markDone(ticket, button) {
      button.disabled = true;
      button.textContent = 'Updating…';
      try {
        const result = await getJSON('/api/tickets/' + encodeURIComponent(ticket.id) + '/done', { method: 'POST' });
        if (!result.ok) throw new Error(result.data.error || 'Could not update the ticket.');
        window.dispatchEvent(new Event('work-notifications:refresh'));
        await loadTickets();
      } catch (error) {
        button.disabled = false;
        button.textContent = 'Try again';
        $('errorBox').textContent = error.message;
        $('errorBox').classList.remove('hidden');
      }
    }

    async function saveAssignment(ticket, assignee, button) {
      button.disabled = true;
      const originalText = button.textContent;
      button.textContent = 'Saving…';
      try {
        const result = await getJSON('/api/tickets/' + encodeURIComponent(ticket.id) + '/assignee', {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ assignee: assignee })
        });
        if (!result.ok) throw new Error(result.data.error || 'Assignee update failed.');
        window.dispatchEvent(new Event('work-notifications:refresh'));
        await loadTickets();
      } catch (error) {
        button.disabled = false;
        button.textContent = originalText;
        $('errorBox').textContent = error.message;
        $('errorBox').classList.remove('hidden');
      }
    }

    async function savePriority(ticket, select) {
      const selected = select.value;
      select.disabled = true;
      try {
        const result = await getJSON('/api/tickets/' + encodeURIComponent(ticket.id) + '/priority', {
          method: 'PATCH',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ priority: selected })
        });
        if (!result.ok) throw new Error(result.data.error || 'Priority update failed.');
        await loadTickets();
      } catch (error) {
        select.disabled = false;
        $('errorBox').textContent = error.message;
        $('errorBox').classList.remove('hidden');
      }
    }

    async function toggleTicketSLA(ticket, button) {
      button.disabled = true;
      try {
        const result = await getJSON('/api/tickets/' + encodeURIComponent(ticket.id) + '/sla', {
          method: 'PATCH', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ paused: !ticket.sla_paused })
        });
        if (!result.ok) throw new Error(result.data.error || 'SLA timer update failed.');
        await loadTickets();
      } catch (error) {
        button.disabled = false;
        $('errorBox').textContent = error.message;
        $('errorBox').classList.remove('hidden');
      }
    }

    async function saveTicketStatus(ticket, select) {
      const selected = select.value;
      select.disabled = true;
      try {
        const result = await getJSON('/api/tickets/' + encodeURIComponent(ticket.id) + '/status', {
          method: 'PATCH',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ status: selected })
        });
        if (!result.ok) throw new Error(result.data.error || 'Status update failed.');
        window.dispatchEvent(new Event('work-notifications:refresh'));
        await loadTickets();
      } catch (error) {
        select.disabled = false;
        select.value = ticket.status || 'pending';
        $('errorBox').textContent = error.message;
        $('errorBox').classList.remove('hidden');
      }
    }

    filter.addEventListener('change', () => { ticketPage = 0; loadTickets(); });
    search.addEventListener('input', () => {
      clearTimeout(ticketSearchTimer);
      ticketSearchTimer = setTimeout(() => { ticketPage = 0; loadTickets(); }, 250);
    });
    dayFilter.addEventListener('change', () => {
      const today = todayInDhaka();
      if (dayFilter.value > today) dayFilter.value = today;
      yearFilter.value = '';
      monthFilter.value = '';
      daysFilter.value = '';
      periodFilter.value = '';
      customDaysWrap.classList.add('hidden');
      syncTicketDateControls();
      ticketPage = 0;
      loadTickets();
    });
    yearFilter.addEventListener('change', loadTicketPeriod);
    monthFilter.addEventListener('change', loadTicketPeriod);
    daysFilter.addEventListener('change', loadTicketDays);
    periodFilter.addEventListener('change', loadTicketPreset);
    $('ticketPrevDay').addEventListener('click', () => setTicketDay(shiftCalendarDay(dayFilter.value || todayInDhaka(), -1)));
    $('ticketNextDay').addEventListener('click', () => {
      const nextDay = shiftCalendarDay(dayFilter.value || todayInDhaka(), 1);
      if (nextDay <= todayInDhaka()) setTicketDay(nextDay);
    });
    dateScopeToggle.addEventListener('click', () => setTicketDay(todayInDhaka()));
    $('ticketAllDates').addEventListener('click', () => {
      dayFilter.value = '';
      yearFilter.value = '';
      monthFilter.value = '';
      daysFilter.value = '';
      periodFilter.value = '';
      customDaysWrap.classList.add('hidden');
      syncTicketDateControls();
      ticketPage = 0;
      loadTickets();
    });
    refresh.addEventListener('click', loadTickets);
    exportButton.addEventListener('click', exportTicketsCSV);
    $('ticketPrevPage').addEventListener('click', () => { if (ticketPage > 0) { ticketPage--; loadTickets(); } });
    $('ticketNextPage').addEventListener('click', () => { if ((ticketPage + 1) * pageSize < ticketTotal) { ticketPage++; loadTickets(); } });
    const initialParams = new URLSearchParams(location.search);
    const requestedDay = initialParams.get('day');
    const requestedQuery = initialParams.get('q');
    dayFilter.value = requestedDay && /^\d{4}-\d{2}-\d{2}$/.test(requestedDay) && requestedDay <= todayInDhaka() ? requestedDay : '';
    if (requestedQuery) search.value = requestedQuery;
    syncTicketDateControls();
    loadTickets();
  })();
