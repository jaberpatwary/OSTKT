(() => {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const categoryNames = { laptop: 'Laptop', pc: 'Desktop PC', monitor: 'Monitor', keyboard: 'Keyboard', mouse: 'Mouse', headphone: 'Headphone', webcam: 'Webcam', ssd: 'SSD', hdd: 'HDD', other: 'Other' };
  const isSerializedCategory = (category) => category === 'laptop' || category === 'pc';
  const movementNames = { stock_added: 'Stock received', issued: 'Issued to employee', returned: 'Returned to stock', archived: 'Equipment removed', details_updated: 'Equipment details updated', transferred: 'Transferred to employee', receipt_confirmed: 'Receipt confirmed' };
  const number = (value) => new Intl.NumberFormat('en').format(Number(value) || 0);
  const escapeHTML = (value) => String(value ?? '').replace(/[&<>"']/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]));
  let inventory = { items: [], issues: [], movements: [], summary: {} };
  let inventoryAdminSnapshot = null;
  let stockCatalogItems = [];
  let canManage = false;
  let employeeTimer = 0;
  let employeeMatches = [];
  let employeeActiveIndex = -1;
  let selectedInventoryEmployee = null;
  let currentInventoryUser = null;
  let laptopReceiptSearchTimer = 0;
  let laptopReceiptMatches = [];
  let laptopReceiptActiveIndex = -1;
  let laptopReceiptReturnFocus = null;
  let inventoryTransferReturnFocus = null;
  let inventorySearchTimer = 0;
  let inventoryRequestSequence = 0;
  let inventoryHistoryOffset = 0;
  let inventoryHistorySequence = 0;
  let inventoryHistorySearchTimer = 0;
  let inventoryHistory = { movements: [], total: 0, limit: 25, offset: 0 };
  let transferEmployeeTimer = 0;
  let transferEmployeeMatches = [];
  let transferEmployeeActiveIndex = -1;
  let transferSelectedEmployee = null;
  const currentInventoryPath = location.pathname.replace(/\/+$/, '') || '/';
  const isInventoryAdminPage = currentInventoryPath === '/admin/inventory';
  const isInventoryRoute = currentInventoryPath === '/inventory' || currentInventoryPath.startsWith('/inventory/') || isInventoryAdminPage;
  const inventoryViewRoutes = {
    overview: '/inventory',
    equipment: '/inventory/equipment',
    assignments: '/inventory/assignments',
    history: '/inventory/history',
    admin: '/admin/inventory',
    'laptops-dashboard': '/inventory/laptops',
    'laptops-assign': '/inventory/laptops/assign',
    'laptop-permanent': '/inventory/laptops/permanent',
    'laptop-temporary': '/inventory/laptops/temporary',
  };
  const inventoryRouteViews = Object.fromEntries(Object.entries(inventoryViewRoutes).map(([view, path]) => [path, view]));
  const inventoryViewCopy = {
    overview: ['ASSET OPERATIONS · OVERVIEW', 'Inventory overview', 'See stock levels, equipment categories, and items that need attention.'],
    equipment: ['ASSET OPERATIONS · EQUIPMENT', 'Equipment catalogue', 'Search equipment and issue available items to employees.'],
    assignments: ['ASSET OPERATIONS · ASSIGNMENTS', 'Assigned equipment', 'Review current holders, temporary loans, returns, and transfers.'],
    history: ['ASSET OPERATIONS · ACTIVITY', 'Inventory activity', 'Find past issues, returns, transfers, stock receipts, and removals.'],
    admin: ['ASSET OPERATIONS · MANAGEMENT', 'Manage inventory', 'Register equipment, record new stock, and review inventory alerts.'],
    'laptops-dashboard': ['ASSET OPERATIONS · LAPTOPS', 'Laptop dashboard', 'Review permanent assignments and temporary loans together.'],
    'laptops-assign': ['ASSET OPERATIONS · LAPTOPS', 'Assign a laptop', 'Choose an available laptop and employee, then record the assignment.'],
    'laptop-permanent': ['ASSET OPERATIONS · LAPTOPS', 'Permanent laptop assignment', 'Choose an available laptop or add one here while assigning it.'],
    'laptop-temporary': ['ASSET OPERATIONS · LAPTOPS', 'Temporary laptop loan', 'Choose an available laptop or add one here while recording the return date.'],
  };

  function showInventoryView(requestedView, allowNavigation = true) {
    const validViews = Object.keys(inventoryViewCopy);
    let view = validViews.includes(requestedView) ? requestedView : (inventoryRouteViews[currentInventoryPath] || 'overview');
    if (view === 'admin' && !canManage && !isInventoryAdminPage) view = 'overview';
    const targetPath = inventoryViewRoutes[view];
    if (allowNavigation && targetPath !== currentInventoryPath) {
      const query = new URLSearchParams();
      if (view === 'equipment' && $('inventoryCategoryFilter')?.value) query.set('category', $('inventoryCategoryFilter').value);
      const queryString = query.toString();
      location.assign(targetPath + (queryString ? `?${queryString}` : ''));
      return view;
    }
    document.querySelectorAll('[data-inventory-view]').forEach((section) => {
      const active = section.dataset.inventoryView === view;
      section.classList.toggle('hidden', !active);
      section.setAttribute('aria-hidden', String(!active));
    });
    document.querySelectorAll('[data-inventory-view-link]').forEach((link) => {
      const active = link.dataset.inventoryViewLink === view;
      if (active) link.setAttribute('aria-current', 'page');
      else link.removeAttribute('aria-current');
      link.classList.toggle('is-active', active);
    });
    const laptopMenu = $('inventoryLaptopMenu');
    if (laptopMenu) {
      const laptopType = view === 'laptops-dashboard' ? 'dashboard' : view === 'laptops-assign' ? 'assign' : view === 'laptop-permanent' ? 'permanent' : view === 'laptop-temporary' ? 'temporary' : '';
      const laptopView = Boolean(laptopType);
      laptopMenu.open = false;
      laptopMenu.querySelector('summary')?.classList.toggle('is-active', laptopView);
      laptopMenu.querySelectorAll('[data-inventory-laptop-option]').forEach((link) => {
        const active = link.dataset.inventoryLaptopOption === laptopType;
        link.classList.toggle('is-active', active);
        if (active) link.setAttribute('aria-current', 'page');
        else link.removeAttribute('aria-current');
      });
    }
    if (view === 'laptops-assign' || view === 'laptop-permanent' || view === 'laptop-temporary') prepareLaptopAssignmentForm(view);
    const [eyebrow, title, description] = inventoryViewCopy[view];
    const eyebrowNode = document.querySelector('.inventory-hero-eyebrow');
    const descriptionNode = document.querySelector('.inventory-hero-copy > div > p:last-child');
    if (eyebrowNode) eyebrowNode.lastChild.textContent = ` ${eyebrow}`;
    if ($('inventoryPageTitle')) $('inventoryPageTitle').textContent = title;
    if (descriptionNode) descriptionNode.textContent = description;
    if (isInventoryRoute) document.title = `${title} · Inventory · Service Desk`;
    if (view === 'admin' && $('inventoryAdminPanel')) $('inventoryAdminPanel').open = true;
    return view;
  }

  const requestedCategory = new URLSearchParams(location.search).get('category');
  const laptopRoute = currentInventoryPath === '/inventory/laptops' || currentInventoryPath.startsWith('/inventory/laptops/');
  if (laptopRoute) $('inventoryCategoryFilter').value = 'laptop';
  else if (requestedCategory && $('inventoryCategoryFilter') && [...$('inventoryCategoryFilter').options].some((option) => option.value === requestedCategory)) {
    $('inventoryCategoryFilter').value = requestedCategory;
  }
  showInventoryView(inventoryRouteViews[currentInventoryPath] || 'overview', false);

  const inventorySyncKey = 'service-desk-inventory-updated';
  const inventorySyncChannel = typeof BroadcastChannel === 'function' ? new BroadcastChannel('service-desk-inventory') : null;

  function notifyInventoryChanged() {
    window.dispatchEvent(new Event('inventory:changed'));
    try {
      inventorySyncChannel?.postMessage('changed');
      localStorage.setItem(inventorySyncKey, String(Date.now()));
    } catch (_) { /* The active page still refreshes if cross-tab storage is unavailable. */ }
  }

  function todayDhaka() {
    return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Dhaka' }).format(new Date());
  }
  function formatDate(value) {
    if (!value) return 'No return date';
    const date = new Date(`${value}T00:00:00Z`);
    return Number.isNaN(date.getTime()) ? value : new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeZone: 'UTC' }).format(date);
  }
  function formatDateTime(value) {
    if (!value) return 'Time not recorded';
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? 'Time not recorded' : new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Dhaka' }).format(date);
  }
  function setError(message = '') {
    const box = $('inventoryError');
    box.textContent = message;
    box.classList.toggle('hidden', !message);
  }
  function setNotice(message, error = false) {
    const box = $('notice');
    box.textContent = message;
    box.className = 'mt-5 rounded-xl border p-3 text-sm ' + (error ? 'border-rose-300 bg-rose-50 text-rose-800' : 'border-emerald-300 bg-emerald-50 text-emerald-800');
    window.clearTimeout(setNotice.timer);
    setNotice.timer = window.setTimeout(() => box.classList.add('hidden'), 5000);
  }
  async function api(path, options = {}) {
    const response = await fetch(path, {
      cache: 'no-store',
      ...options,
      headers: { ...(options.body ? { 'Content-Type': 'application/json' } : {}), ...(options.headers || {}) },
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || `Request failed (${response.status})`);
    return data;
  }
  function setSummary(summary = {}) {
    $('inventoryTotalUnits').textContent = number(summary.total_units);
    $('inventoryAvailableUnits').textContent = number(summary.available_units);
    $('inventoryIssuedUnits').textContent = number(summary.issued_units);
    $('inventoryActiveAllocations').textContent = number(summary.active_allocations);
    $('inventoryOverdueLoans').textContent = number(summary.overdue_loans);
    $('inventoryLowStockItems').textContent = number(summary.low_stock_items);
    $('inventoryWarrantyExpired').textContent = number(summary.warranty_expired);
    $('inventoryWarrantyExpiring').textContent = number(summary.warranty_expiring_30_days);
  }
  function prepareLaptopAssignmentForm(view) {
    const unified = view === 'laptops-assign';
    const temporary = view === 'laptop-temporary';
    const host = unified ? $('inventoryLaptopAssignFormHost') : $(temporary ? 'inventoryLaptopTemporaryFormHost' : 'inventoryLaptopPermanentFormHost');
    const workspace = $('inventoryIssueWorkspace');
    if (host && workspace.parentElement !== host) host.append(workspace);
    workspace.dataset.laptopAssignmentMode = view;
    workspace.classList.remove('hidden');
    $('inventoryIssueHeading').textContent = unified ? 'Assign a laptop' : temporary ? 'Register temporary laptop loan' : 'Register permanent laptop assignment';
    $('inventoryIssueItemLabel').textContent = 'Choose an available laptop below, or add one here while assigning it.';
    $('inventoryLaptopExistingPanel').classList.remove('hidden');
    setQuickLaptopMode(false);
    $('inventoryAssignmentTypeField').classList.toggle('hidden', !unified);
    $('inventoryAssignmentType').value = temporary ? 'temporary' : 'permanent';
    $('inventoryIssueQuantityField').classList.add('hidden');
    $('inventoryIssueQuantity').value = '1';
    $('inventoryIssueQuantity').disabled = true;
    $('inventoryIssueCancel').classList.add('hidden');
    updateLaptopIssueButtonText();
    $('inventoryDueDate').min = todayDhaka();
    updateDueDateVisibility();
    fillLaptopAssignmentOptions();
  }
  function setQuickLaptopMode(enabled) {
    const workspace = $('inventoryIssueWorkspace');
    const existingPanel = $('inventoryLaptopExistingPanel');
    const quickPanel = $('inventoryLaptopQuickAddPanel');
    if (!workspace || !existingPanel || !quickPanel) return;
    workspace.dataset.quickLaptopMode = enabled ? 'true' : 'false';
    existingPanel.classList.toggle('hidden', enabled);
    quickPanel.classList.toggle('hidden', !enabled);
    const select = $('inventoryLaptopItem');
    if (select) {
      select.required = !enabled;
      if (enabled) select.value = '';
    }
    $('inventoryIssueItemId').value = '';
    const quickFields = ['inventoryQuickLaptopName', 'inventoryQuickLaptopManufacturer', 'inventoryQuickLaptopModel', 'inventoryQuickLaptopAssetTag', 'inventoryQuickLaptopSerial'];
    quickFields.forEach((id) => {
      const field = $(id);
      if (!field) return;
      field.disabled = !enabled;
      field.required = enabled && id === 'inventoryQuickLaptopName';
      if (!enabled) field.value = '';
    });
    const toggle = $('inventoryLaptopQuickAddToggle');
    if (toggle) toggle.textContent = enabled ? 'Add and assign a new laptop' : 'Laptop is not listed? Add it and assign it now';
    const mode = workspace.dataset.laptopAssignmentMode;
    if (mode) updateLaptopIssueButtonText();
    updateLaptopAssignmentSelection();
  }
  function updateLaptopIssueButtonText() {
    const workspace = $('inventoryIssueWorkspace');
    const mode = workspace?.dataset.laptopAssignmentMode || '';
    if (!mode) return;
    const temporary = mode === 'laptop-temporary' || mode === 'laptops-assign' && $('inventoryAssignmentType').value === 'temporary';
    const quickMode = workspace.dataset.quickLaptopMode === 'true';
    $('inventoryIssueSubmit').textContent = quickMode
      ? temporary ? 'Add laptop and register loan' : 'Add laptop and assign permanently'
      : mode === 'laptops-assign'
        ? temporary ? 'Assign temporary laptop' : 'Assign permanent laptop'
        : temporary ? 'Register temporary loan' : 'Register permanent assignment';
  }
  function updateLaptopAssignmentSelection() {
    const quickMode = $('inventoryIssueWorkspace')?.dataset.quickLaptopMode === 'true';
    if (quickMode) {
      $('inventoryIssueItemId').value = '';
      $('inventoryIssueSubmit').disabled = false;
      $('inventoryIssueItemLabel').textContent = 'The new laptop will be added and assigned together.';
      return;
    }
    const item = inventory.items.find((candidate) => String(candidate.id) === $('inventoryLaptopItem').value && candidate.category === 'laptop');
    $('inventoryIssueItemId').value = item ? String(item.id) : '';
    $('inventoryIssueItemLabel').textContent = item
      ? `${item.name}${item.asset_tag ? ` · ${item.asset_tag}` : ''} · ready to assign`
      : 'Choose an available tagged laptop below.';
    $('inventoryIssueQuantity').value = '1';
    $('inventoryIssueSubmit').disabled = laptopRoute && !item;
  }
  function fillLaptopAssignmentOptions() {
    const select = $('inventoryLaptopItem');
    if (!select || !laptopRoute) return;
    const selectedID = select.value;
    const available = inventory.items.filter((item) => item.category === 'laptop' && item.is_serialized && item.available_quantity > 0 && (!item.condition || item.condition === 'good'));
    select.replaceChildren(new Option(available.length ? 'Choose a laptop…' : 'No available laptops', ''));
    available.forEach((item) => select.add(new Option(`${item.name}${item.asset_tag ? ` · ${item.asset_tag}` : ''}`, String(item.id))));
    if (available.some((item) => String(item.id) === selectedID)) select.value = selectedID;
    $('inventoryLaptopSelectHint').textContent = available.length
      ? `${available.length} available laptop(s). Each tagged laptop can be assigned only once at a time.`
      : 'No available laptops. Ask a manager to register a laptop or record a return first.';
    updateLaptopAssignmentSelection();
  }
  function fillStockItems() {
    const select = $('inventoryStockItem');
    const eligible = stockCatalogItems.filter((item) => !item.is_serialized);
    select.replaceChildren(new Option(eligible.length ? 'Choose an item…' : 'No shared-stock items to restock', ''));
    eligible.forEach((item) => select.add(new Option(`${item.name} · ${item.available_quantity} available`, String(item.id))));
  }
  function itemCard(item) {
    const card = document.createElement('article');
    card.className = 'record-card flex min-w-0 flex-col p-4';
    const header = document.createElement('div');
    header.className = 'flex items-start justify-between gap-3';
    const titleWrap = document.createElement('div');
    titleWrap.className = 'min-w-0';
    const category = document.createElement('p');
    category.className = 'text-xs font-extrabold uppercase tracking-wider text-teal-700';
    category.textContent = categoryNames[item.category] || 'Other';
    const title = document.createElement('h4');
    title.className = 'mt-1 break-words text-base font-extrabold text-slate-900';
    title.textContent = item.name;
    titleWrap.append(category, title);
    const stockBadge = document.createElement('span');
    const low = !item.is_serialized && item.minimum_stock > 0 && item.available_quantity <= item.minimum_stock;
    const conditionHeld = item.is_serialized && item.condition && item.condition !== 'good';
    stockBadge.className = `shrink-0 rounded-full px-2.5 py-1 text-xs font-bold ${conditionHeld || low ? 'bg-rose-50 text-rose-700' : item.available_quantity ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-800'}`;
    stockBadge.textContent = conditionHeld ? (item.condition === 'repair' ? 'Under repair' : 'Damaged') : low ? 'Low stock' : item.available_quantity ? 'In stock' : item.is_serialized ? 'Assigned' : 'Out of stock';
    header.append(titleWrap, stockBadge);

    const quantity = document.createElement('div');
    quantity.className = 'mt-4 flex items-end justify-between gap-3';
    const available = document.createElement('strong');
    available.className = 'text-3xl font-extrabold text-slate-900';
    available.textContent = number(item.available_quantity);
    const availableLabel = document.createElement('span');
    availableLabel.className = 'ml-2 text-xs font-semibold text-slate-500';
    availableLabel.textContent = `available / ${number(item.total_quantity)} total`;
    const quantityLabel = document.createElement('div');
    quantityLabel.append(available, availableLabel);
    const minimum = document.createElement('span');
    minimum.className = 'text-right text-[11px] text-slate-500';
    minimum.textContent = item.is_serialized ? 'Single tagged unit' : `Alert at ${number(item.minimum_stock)}`;
    quantity.append(quantityLabel, minimum);

    const details = document.createElement('p');
    details.className = 'mt-2 min-h-10 text-xs leading-5 text-slate-500';
    const detailParts = [item.manufacturer, item.model, item.sku ? `SKU ${item.sku}` : '', item.asset_tag ? `Tag ${item.asset_tag}` : '', item.serial_number ? `Serial ${item.serial_number}` : '', conditionHeld ? `Condition ${item.condition}` : '', item.supplier ? `Supplier ${item.supplier}` : '', item.purchase_date ? `Purchased ${formatDate(item.purchase_date)}` : '', item.warranty_expiry ? `Warranty to ${formatDate(item.warranty_expiry)}` : ''].filter(Boolean);
    details.textContent = detailParts.join(' · ') || 'No model details added.';
    if (item.notes) {
      const notes = document.createElement('p');
      notes.className = 'mt-1 line-clamp-2 text-xs text-slate-500';
      notes.textContent = item.notes;
      card.append(header, quantity, details, notes);
    } else {
      card.append(header, quantity, details);
    }
    const actions = document.createElement('div');
    actions.className = 'mt-auto flex flex-wrap gap-2 border-t border-slate-200 pt-3';
    const issue = document.createElement('button');
    issue.type = 'button';
    issue.className = 'rounded-lg bg-indigo-600 px-3 py-2 text-xs font-bold text-white hover:bg-indigo-700 disabled:cursor-not-allowed disabled:opacity-45';
    issue.textContent = 'Issue to employee';
    issue.disabled = item.available_quantity < 1 || conditionHeld;
    if (conditionHeld) issue.title = 'Update the device condition to Good before issuing it.';
    issue.addEventListener('click', () => openIssue(item));
    actions.append(issue);
    if (canManage && isInventoryAdminPage && !item.is_serialized) {
      const restock = document.createElement('button');
      restock.type = 'button';
      restock.className = 'rounded-lg border border-teal-300 bg-teal-50 px-3 py-2 text-xs font-bold text-teal-800 hover:bg-teal-100';
      restock.textContent = 'Add stock';
      restock.addEventListener('click', () => revealAdminForm('inventoryStockForm', item.id));
      actions.append(restock);
    }
    if (canManage && isInventoryAdminPage) {
      const edit = document.createElement('button');
      edit.type = 'button';
      edit.className = 'rounded-lg border border-slate-300 px-3 py-2 text-xs font-bold text-slate-700 hover:bg-slate-50';
      edit.textContent = 'Edit details';
      edit.addEventListener('click', () => editInventoryItem(item));
      actions.append(edit);
    }
    if (canManage && isInventoryAdminPage) {
      const archive = document.createElement('button');
      archive.type = 'button';
      archive.className = 'rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-xs font-bold text-rose-800 hover:bg-rose-100 disabled:cursor-not-allowed disabled:opacity-50';
      archive.textContent = 'Remove equipment';
      archive.disabled = item.available_quantity !== item.total_quantity;
      archive.title = archive.disabled ? 'Return all assigned equipment before removing this item.' : 'Remove from active inventory while keeping its history.';
      archive.addEventListener('click', async () => {
        if (archive.disabled || !window.confirm(`Remove “${item.name}” from active inventory? Its assignment and movement history will be kept.`)) return;
        archive.disabled = true;
        archive.textContent = 'Removing…';
        try {
          await api(`/api/platform/inventory/items/${item.id}`, { method: 'DELETE' });
          setNotice(`${item.name} removed from active inventory. Its history was retained.`);
          await loadInventory();
          notifyInventoryChanged();
        } catch (error) {
          setNotice(error.message || 'Equipment could not be removed.', true);
          archive.disabled = false;
          archive.textContent = 'Remove equipment';
        }
      });
      actions.append(archive);
    }
    card.append(actions);
    return card;
  }
  function renderItems() {
    const trackedItems = inventory.items.filter((item) => item.is_serialized);
    const otherItems = inventory.items.filter((item) => !item.is_serialized);
    const categoryFilter = $('inventoryCategoryFilter').value;
    const categoryHeadings = { laptop: 'Laptops', pc: 'Desktop PCs', monitor: 'Monitors', keyboard: 'Keyboards', mouse: 'Mice', headphone: 'Headphones', webcam: 'Webcams', ssd: 'SSDs', hdd: 'HDDs', other: 'Other equipment' };
    const showTrackedSection = categoryFilter ? isSerializedCategory(categoryFilter) : trackedItems.length > 0;
    const showOtherSection = categoryFilter ? !isSerializedCategory(categoryFilter) : otherItems.length > 0;
    $('inventoryTrackedSection').classList.toggle('hidden', !showTrackedSection);
    $('inventoryOtherItemsSection').classList.toggle('hidden', !showOtherSection);
    $('inventoryOtherItemsHeading').textContent = categoryHeadings[categoryFilter] || 'Shared equipment';
    $('inventoryTrackedItemsHeading').textContent = categoryFilter === 'pc' ? 'Desktop PCs' : categoryFilter === 'laptop' ? 'Laptops' : 'Individually tracked computers';
    $('inventoryTrackedItemsList').replaceChildren(...trackedItems.map(itemCard));
    $('inventoryItemsList').replaceChildren(...otherItems.map(itemCard));
    $('inventoryTrackedItemsEmpty').classList.toggle('hidden', trackedItems.length > 0);
    $('inventoryItemsEmpty').classList.toggle('hidden', otherItems.length > 0);
    $('inventoryItemsEmpty').textContent = 'No matching items in ' + (categoryHeadings[categoryFilter] || 'other equipment') + '.';
    const searchText = $('inventorySearch').value.trim();
    $('inventoryNoStockResults').textContent = searchText
      ? 'No inventory items match “' + searchText + '”.'
      : 'No inventory items are registered yet. Admins can add them in Inventory Admin.';
    $('inventoryNoStockResults').classList.toggle('hidden', inventory.items.length > 0 || Boolean(categoryFilter));
    $('inventoryStockSummary').textContent = `${number(inventory.items.length)} total stock record(s)`;
    $('inventoryTrackedItemsSummary').textContent = `${number(trackedItems.length)} laptop/PC device(s) · each tracked by its own asset tag`;
    $('inventoryTrackedItemsEmpty').textContent = `No ${categoryHeadings[categoryFilter]?.toLowerCase() || 'tagged computers'} match this search.`;
    $('inventoryItemsSummary').textContent = `${number(otherItems.length)} ${categoryFilter ? 'matching stock' : 'shared stock'} record(s) · total units include currently issued equipment`;
    fillStockItems();
  }
  function issueCard(issue) {
    const card = document.createElement('article');
    card.className = 'record-card grid gap-3 p-4 sm:grid-cols-[minmax(0,1fr)_auto]';
    const details = document.createElement('div');
    details.className = 'min-w-0';
    const title = document.createElement('h4');
    title.className = 'break-words font-extrabold text-slate-900';
    title.textContent = `${issue.item_name}${issue.asset_tag ? ` · ${issue.asset_tag}` : ''}`;
    const employee = document.createElement('p');
    employee.className = 'mt-1 text-sm font-semibold text-slate-700';
    employee.textContent = `With ${issue.employee_name}${issue.employee_id ? ` · ID ${issue.employee_id}` : ''}`;
    const department = document.createElement('p');
    department.className = 'mt-0.5 text-xs text-slate-500';
    department.textContent = issue.department ? `Department: ${issue.department}` : '';
    const outstanding = issue.quantity - issue.returned_quantity;
    const overdue = issue.assignment_type === 'temporary' && issue.due_date && issue.due_date < todayDhaka();
    const meta = document.createElement('p');
    meta.className = 'mt-2 text-xs leading-5 text-slate-500';
    meta.textContent = `${issue.assignment_type === 'temporary' ? 'Temporary loan' : 'Permanent assignment'} · ${number(outstanding)} still out · Issued ${formatDate(issue.issued_at?.slice(0, 10))}${issue.due_date ? ` · Return by ${formatDate(issue.due_date)}` : ''}${issue.ticket_number ? ` · ${issue.ticket_number}` : ''}`;
    details.append(title, employee);
    if (issue.department) details.append(department);
    details.append(meta);
    if (issue.notes) {
      const notes = document.createElement('p');
      notes.className = 'mt-1 whitespace-pre-wrap text-xs text-slate-500';
      notes.textContent = issue.notes;
      details.append(notes);
    }
    const actionWrap = document.createElement('div');
    actionWrap.className = 'flex min-w-36 flex-col items-stretch justify-center gap-2';
    if (overdue) {
      const badge = document.createElement('span');
      badge.className = 'rounded-full bg-rose-50 px-2.5 py-1 text-center text-xs font-bold text-rose-700';
      badge.textContent = 'Overdue';
      actionWrap.append(badge);
    }
    const quantity = document.createElement('input');
    quantity.type = 'number';
    quantity.min = '1';
    quantity.max = String(outstanding);
    quantity.value = String(outstanding);
    quantity.className = 'field';
    quantity.setAttribute('aria-label', `Quantity to return for ${issue.item_name}`);
    const note = document.createElement('input');
    note.type = 'text';
    note.maxLength = 1000;
    note.placeholder = 'Return note (optional)';
    note.className = 'field';
    note.setAttribute('aria-label', `Return note for ${issue.item_name}`);
    const returnButton = document.createElement('button');
    returnButton.type = 'button';
    returnButton.className = 'rounded-lg border border-emerald-300 bg-emerald-50 px-3 py-2 text-xs font-bold text-emerald-800 hover:bg-emerald-100 disabled:opacity-50';
    returnButton.textContent = 'Record return';
    returnButton.addEventListener('click', async () => {
      const amount = Number(quantity.value);
      if (!Number.isInteger(amount) || amount < 1 || amount > outstanding) {
        setError(`Return quantity must be between 1 and ${outstanding}.`);
        quantity.focus();
        return;
      }
      returnButton.disabled = true;
      returnButton.textContent = 'Saving…';
      setError();
      try {
        await api(`/api/platform/inventory/issues/${issue.id}/return`, { method: 'POST', body: JSON.stringify({ quantity: amount, notes: note.value.trim() }) });
        setNotice(`${amount} ${issue.item_name} unit(s) returned to stock.`);
        await loadInventory();
        notifyInventoryChanged();
      } catch (error) {
        setError(error.message || 'Return could not be recorded.');
      } finally {
        returnButton.disabled = false;
        returnButton.textContent = 'Record return';
      }
    });
    actionWrap.append(quantity, note, returnButton);
    if (canManage) {
      const transferButton = document.createElement('button');
      transferButton.type = 'button';
      transferButton.className = 'rounded-lg border border-indigo-300 px-3 py-2 text-xs font-bold text-indigo-800 hover:bg-indigo-50';
      transferButton.textContent = 'Transfer to another employee';
      transferButton.addEventListener('click', () => openTransfer(issue));
      actionWrap.append(transferButton);
    }
    card.append(details, actionWrap);
    return card;
  }
  function renderIssues() {
    const permanentLaptops = inventory.issues.filter((issue) => isSerializedCategory(issue.category) && issue.assignment_type === 'permanent');
    const temporaryLaptops = inventory.issues.filter((issue) => isSerializedCategory(issue.category) && issue.assignment_type === 'temporary');
    const otherIssues = inventory.issues.filter((issue) => !isSerializedCategory(issue.category));
    const categoryFilter = $('inventoryCategoryFilter').value;
    const trackedCategorySelected = isSerializedCategory(categoryFilter);
    const otherCategorySelected = Boolean(categoryFilter && !trackedCategorySelected);
    const showPermanentGroup = trackedCategorySelected || (!categoryFilter && permanentLaptops.length > 0);
    const showTemporaryGroup = trackedCategorySelected || (!categoryFilter && temporaryLaptops.length > 0);
    const showOtherGroup = otherCategorySelected || (!categoryFilter && otherIssues.length > 0);
    $('inventoryLaptopPermanentGroup').classList.toggle('hidden', !showPermanentGroup);
    $('inventoryLaptopTemporaryGroup').classList.toggle('hidden', !showTemporaryGroup);
    $('inventoryOtherIssuesGroup').classList.toggle('hidden', !showOtherGroup);
    $('inventoryIssuesNoResults').classList.toggle('hidden', inventory.issues.length > 0 || Boolean(categoryFilter));
    $('inventoryLaptopPermanentList').replaceChildren(...permanentLaptops.map(issueCard));
    $('inventoryLaptopTemporaryList').replaceChildren(...temporaryLaptops.map(issueCard));
    $('inventoryOtherIssuesList').replaceChildren(...otherIssues.map(issueCard));
    $('inventoryLaptopPermanentEmpty').classList.toggle('hidden', permanentLaptops.length > 0);
    $('inventoryLaptopTemporaryEmpty').classList.toggle('hidden', temporaryLaptops.length > 0);
    $('inventoryOtherIssuesEmpty').classList.toggle('hidden', otherIssues.length > 0);
    $('inventoryIssuesSummary').textContent = `${number(inventory.issues.length)} active assignment(s) · laptops and PCs are split by permanent use and temporary loan`;
    $('inventoryLaptopPermanentSummary').textContent = `${number(permanentLaptops.length)} active permanent laptop/PC assignment(s)`;
    $('inventoryLaptopTemporarySummary').textContent = `${number(temporaryLaptops.length)} active temporary laptop/PC loan(s)`;
    $('inventoryOtherIssuesSummary').textContent = `${number(otherIssues.length)} active peripheral, monitor, or storage assignment(s) / loan(s)`;
  }
  function laptopDashboardCard(issue) {
    const card = document.createElement('article');
    card.className = 'inventory-laptop-dashboard-card';
    const heading = document.createElement('div');
    heading.className = 'flex min-w-0 items-start justify-between gap-3';
    const name = document.createElement('strong');
    name.textContent = `${issue.item_name}${issue.asset_tag ? ` · ${issue.asset_tag}` : ''}`;
    const canConfirmAssignment = issue.category === 'laptop' && !issue.recipient_received_at && currentUserCanConfirmLaptop(issue);
    const status = canConfirmAssignment ? document.createElement('button') : document.createElement('span');
    status.className = `inventory-laptop-receipt-status ${issue.recipient_received_at ? (issue.assignment_type === 'permanent' ? 'permanent' : 'received') : 'waiting'}`;
    status.textContent = issue.assignment_type === 'permanent'
      ? (issue.recipient_received_at ? 'Permanent' : 'Waiting for acceptance')
      : (issue.recipient_received_at ? 'Received' : 'Waiting for receipt');
    if (canConfirmAssignment) {
      status.type = 'button';
      status.title = 'Enter the recipient name to confirm receipt';
      status.addEventListener('click', () => openLaptopReceiptConfirmation(issue));
    }
    heading.append(name, status);
    const holder = document.createElement('p');
    holder.textContent = `With ${issue.employee_name}${issue.employee_id ? ` · ID ${issue.employee_id}` : ''}`;
    const dates = document.createElement('small');
    dates.textContent = `Issued ${formatDate(issue.issued_at?.slice(0, 10))}${issue.due_date ? ` · Return by ${formatDate(issue.due_date)}` : ''}`;
    const issuer = document.createElement('small');
    issuer.textContent = `Given by ${issue.issued_by || 'Name unavailable'}`;
    card.append(heading, holder, issuer, dates);
    if (issue.recipient_received_at) {
      const receipt = document.createElement('small');
      const receiverName = issue.recipient_received_name || issue.employee_name || 'Name not recorded';
      const confirmer = issue.recipient_received_by && compactIdentity(issue.recipient_received_by) !== compactIdentity(receiverName) ? ` · Confirmed by ${issue.recipient_received_by}` : '';
      receipt.textContent = `Received by ${receiverName}${confirmer} · ${formatDateTime(issue.recipient_received_at)}`;
      card.append(receipt);
      if (issue.recipient_note) {
        const note = document.createElement('small');
        note.textContent = `Note: ${issue.recipient_note}`;
        card.append(note);
      }
    }
    if (canConfirmAssignment) {
      const accept = document.createElement('button');
      accept.type = 'button';
      accept.className = 'inventory-laptop-accept-button';
      accept.textContent = 'Enter name to accept';
      accept.addEventListener('click', () => openLaptopReceiptConfirmation(issue));
      card.append(accept);
    }
    return card;
  }
  function compactIdentity(value) {
    return String(value ?? '').toLocaleLowerCase().replace(/[^\p{L}\p{N}]/gu, '');
  }
  function currentUserIsLaptopRecipient(issue) {
    const username = compactIdentity(currentInventoryUser?.username);
    const displayName = compactIdentity(currentInventoryUser?.display_name);
    const employeeName = compactIdentity(issue.employee_name);
    const employeeID = compactIdentity(issue.employee_id);
    return Boolean((employeeName && (employeeName === username || employeeName === displayName)) || (employeeID && employeeID === username));
  }
  function currentUserCanConfirmLaptop(issue) {
    return ['admin', 'manager', 'agent'].includes(currentInventoryUser?.role) || currentUserIsLaptopRecipient(issue);
  }
  function openLaptopReceiptConfirmation(issue) {
    const workspace = $('laptopReceiptWorkspace');
    laptopReceiptReturnFocus = document.activeElement;
    $('laptopReceiptForm').reset();
    $('laptopReceiptError').textContent = '';
    $('laptopReceiptError').classList.add('hidden');
    $('laptopReceiptItem').textContent = `${issue.item_name}${issue.asset_tag ? ` · ${issue.asset_tag}` : ''} · Assigned to: ${issue.employee_name}`;
    workspace.dataset.issueId = String(issue.id);
    hideLaptopReceiptSuggestions();
    workspace.classList.remove('hidden');
    workspace.classList.add('flex');
    $('laptopReceiptEmployeeName').focus({ preventScroll: true });
  }
  function closeLaptopReceiptConfirmation() {
    const workspace = $('laptopReceiptWorkspace');
    workspace.classList.add('hidden');
    workspace.classList.remove('flex');
    delete workspace.dataset.issueId;
    $('laptopReceiptForm').reset();
    $('laptopReceiptError').textContent = '';
    $('laptopReceiptError').classList.add('hidden');
    hideLaptopReceiptSuggestions();
    window.clearTimeout(laptopReceiptSearchTimer);
    if (laptopReceiptReturnFocus?.isConnected) laptopReceiptReturnFocus.focus();
    laptopReceiptReturnFocus = null;
  }
  function hideLaptopReceiptSuggestions() {
    const box = $('laptopReceiptSuggestions');
    box.classList.add('hidden');
    box.replaceChildren();
    $('laptopReceiptEmployeeName').setAttribute('aria-expanded', 'false');
    laptopReceiptMatches = [];
    laptopReceiptActiveIndex = -1;
  }
  function chooseLaptopReceiptEmployee(index) {
    const employee = laptopReceiptMatches[index];
    if (!employee) return;
    $('laptopReceiptEmployeeName').value = employee.Name || '';
    hideLaptopReceiptSuggestions();
  }
  async function searchLaptopReceiptEmployees() {
    const query = $('laptopReceiptEmployeeName').value.trim();
    if (query.length < 2) {
      hideLaptopReceiptSuggestions();
      return;
    }
    try {
      const data = await api('/api/it-team?q=' + encodeURIComponent(query));
      if (query !== $('laptopReceiptEmployeeName').value.trim()) return;
      laptopReceiptMatches = Array.isArray(data.matches) ? data.matches.slice(0, 8) : [];
      const box = $('laptopReceiptSuggestions');
      box.replaceChildren();
      laptopReceiptMatches.forEach((employee, index) => {
        const option = document.createElement('button');
        option.type = 'button';
        option.role = 'option';
        option.className = 'block w-full rounded-lg px-3 py-2 text-left text-sm text-slate-800 hover:bg-teal-50';
        option.setAttribute('aria-selected', String(index === laptopReceiptActiveIndex));
        const name = document.createElement('strong');
        name.textContent = employee.Name || 'Employee';
        const details = document.createElement('small');
        details.className = 'ml-2 text-xs text-slate-500';
        details.textContent = [employee.EmployeeID ? `ID ${employee.EmployeeID}` : '', employee.Department || ''].filter(Boolean).join(' · ');
        option.append(name, details);
        option.addEventListener('click', () => chooseLaptopReceiptEmployee(index));
        box.append(option);
      });
      box.classList.toggle('hidden', laptopReceiptMatches.length === 0);
      $('laptopReceiptEmployeeName').setAttribute('aria-expanded', String(laptopReceiptMatches.length > 0));
    } catch {
      hideLaptopReceiptSuggestions();
    }
  }
  function renderLaptopDashboard() {
    const permanentList = $('laptopDashboardPermanentList');
    if (!permanentList) return;
    // The dashboard is an action queue: once the recipient confirms receipt,
    // keep that assignment in Assignments/History but remove it from here.
    const laptops = inventory.issues.filter((issue) => issue.category === 'laptop' && !issue.recipient_received_at);
    const permanent = laptops.filter((issue) => issue.assignment_type === 'permanent');
    const temporary = laptops.filter((issue) => issue.assignment_type === 'temporary');
    $('laptopDashboardPermanentCount').textContent = number(permanent.length);
    $('laptopDashboardTemporaryCount').textContent = number(temporary.length);
    $('laptopDashboardAwaitingCount').textContent = number(laptops.length);
    permanentList.replaceChildren(...permanent.map(laptopDashboardCard));
    $('laptopDashboardTemporaryList').replaceChildren(...temporary.map(laptopDashboardCard));
    const permanentEmpty = $('laptopDashboardPermanentEmpty');
    permanentEmpty.classList.toggle('hidden', permanent.length > 0);
    permanentEmpty.textContent = 'No permanent laptop assignments are waiting for receipt.';
    const temporaryEmpty = $('laptopDashboardTemporaryEmpty');
    temporaryEmpty.classList.toggle('hidden', temporary.length > 0);
    temporaryEmpty.textContent = 'No temporary laptop loans are waiting for receipt.';
    const temporaryHeading = $('laptopDashboardTemporaryHeading');
    if (temporaryHeading) temporaryHeading.textContent = 'Temporary loans waiting for receipt';
    const temporaryDescription = $('laptopDashboardTemporaryDescription');
    if (temporaryDescription) temporaryDescription.textContent = 'Only unreceived temporary laptops appear here';
    const permanentHeading = $('laptopDashboardPermanentHeading');
    if (permanentHeading) permanentHeading.textContent = 'Permanent assignments waiting for receipt';
    const permanentDescription = $('laptopDashboardPermanentDescription');
    if (permanentDescription) permanentDescription.textContent = 'Only unreceived permanent laptops appear here';
  }
  function renderMovements() {
    const list = $('inventoryMovementsList');
    list.replaceChildren();
    inventoryHistory.movements.forEach((movement) => {
      const row = document.createElement('article');
      row.className = 'inventory-history-entry';
      const content = document.createElement('div');
      content.className = 'inventory-history-entry-content';
      const header = document.createElement('div');
      header.className = 'inventory-history-entry-header';
      const kind = document.createElement('span');
      kind.className = 'inventory-history-type-pill';
      kind.dataset.movement = movement.movement_type;
      kind.textContent = movementNames[movement.movement_type] || movement.movement_type;
      const title = document.createElement('h3');
      title.className = 'inventory-history-entry-title';
      title.textContent = movement.item_name || 'Equipment';
      header.append(kind, title);
      if (movement.auto_ticket_number) {
        const ticket = document.createElement('span');
        ticket.className = 'inventory-history-ticket';
        ticket.textContent = `Auto ticket ${movement.auto_ticket_number}`;
        header.append(ticket);
      }
      const facts = document.createElement('div');
      facts.className = 'inventory-history-entry-facts';
      const addFact = (label, value) => {
        if (!value) return;
        const fact = document.createElement('span');
        fact.className = 'inventory-history-fact';
        const factLabel = document.createElement('strong');
        factLabel.textContent = `${label}: `;
        fact.append(factLabel, document.createTextNode(value));
        facts.append(fact);
      };
      if (movement.employee_name) {
        addFact('Given to', movement.employee_name);
        if (movement.employee_id) addFact('Employee ID', movement.employee_id);
        addFact('Department', movement.department || 'Not recorded');
        addFact('Phone', movement.employee_phone || 'Not recorded');
      }
      addFact(movement.movement_type === 'issued' || movement.movement_type === 'transferred' ? 'Given by' : 'Recorded by', movement.actor_name || 'Not recorded');
      if (movement.assignment_type) addFact('Assignment', movement.assignment_type);
      if (movement.notes) addFact('Note', movement.notes);
      content.append(header, facts);
      const meta = document.createElement('div');
      meta.className = 'inventory-history-entry-meta';
      const quantity = movement.movement_type === 'details_updated'
        ? 'Details updated'
        : movement.movement_type === 'receipt_confirmed'
          ? 'Receipt confirmed'
        : movement.movement_type === 'transferred'
          ? `Transferred ${number(movement.quantity)}`
          : movement.movement_type === 'archived'
            ? `Archived ${number(movement.quantity)}`
            : `${movement.movement_type === 'issued' ? '−' : '+'}${number(movement.quantity)}`;
      const quantityLabel = document.createElement('strong');
      quantityLabel.textContent = quantity;
      const dateTime = document.createElement('time');
      dateTime.dateTime = movement.created_at || '';
      dateTime.textContent = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Dhaka' }).format(new Date(movement.created_at));
      meta.append(quantityLabel, dateTime);
      row.append(content, meta);
      list.append(row);
    });
    $('inventoryMovementsEmpty').classList.toggle('hidden', inventoryHistory.movements.length > 0);
  }
  async function loadInventoryHistory() {
    const requestSequence = ++inventoryHistorySequence;
    const params = new URLSearchParams({ limit: '25', offset: String(inventoryHistoryOffset) });
    const query = $('inventoryHistorySearch').value.trim();
    const category = $('inventoryHistoryCategory').value;
    const type = $('inventoryHistoryType').value;
    const from = $('inventoryHistoryFrom').value;
    const to = $('inventoryHistoryTo').value;
    if (query) params.set('q', query);
    if (category) params.set('category', category);
    if (type) params.set('type', type);
    if (from) params.set('from', from);
    if (to) params.set('to', to);
    const categoryNames = { laptop: 'Laptop', pc: 'Desktop PC', monitor: 'Monitor', keyboard: 'Keyboard', mouse: 'Mouse', headphone: 'Headphone', webcam: 'Webcam', ssd: 'SSD', hdd: 'HDD', other: 'Other equipment' };
    $('inventoryHistoryScope').textContent = category ? `${categoryNames[category] || 'Equipment'} activity log` : 'All equipment activity logs';
    $('inventoryHistoryError').classList.add('hidden');
    $('inventoryHistoryPage').textContent = 'Loading history…';
    $('inventoryHistoryExport').href = '/api/platform/inventory/history.csv?' + new URLSearchParams([...params].filter(([key]) => key !== 'limit' && key !== 'offset')).toString();
    try {
      const page = await api('/api/platform/inventory/history?' + params.toString());
      if (requestSequence !== inventoryHistorySequence) return;
      inventoryHistory = page;
      renderMovements();
      const start = page.total ? page.offset + 1 : 0;
      const end = Math.min(page.offset + page.movements.length, page.total);
      $('inventoryHistoryPage').textContent = `${number(start)}–${number(end)} of ${number(page.total)} records`;
      $('inventoryHistoryPrev').disabled = page.offset <= 0;
      $('inventoryHistoryNext').disabled = page.offset + page.movements.length >= page.total;
    } catch (error) {
      if (requestSequence !== inventoryHistorySequence) return;
      $('inventoryHistoryPage').textContent = 'History could not be loaded.';
      $('inventoryHistoryError').textContent = error.message || 'Inventory history could not be loaded.';
      $('inventoryHistoryError').classList.remove('hidden');
      $('inventoryHistoryPrev').disabled = inventoryHistoryOffset <= 0;
      $('inventoryHistoryNext').disabled = true;
    }
  }
  const inventoryCategoryIcons = {
    all: '<path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z"/>',
    laptop: '<rect x="4" y="4" width="16" height="12" rx="2"/><path d="M2 20h20M9 16l-1 4m7-4 1 4"/>',
    pc: '<rect x="3" y="4" width="14" height="12" rx="2"/><path d="M7 20h6m-3-4v4m8-11h3v11h-3z"/>',
    keyboard: '<rect x="3" y="6" width="18" height="12" rx="2"/><path d="M6 10h.01M9 10h.01M12 10h.01M15 10h.01M18 10h.01M7 14h10"/>',
    mouse: '<path d="M12 3a7 7 0 0 0-7 7v4a7 7 0 0 0 14 0v-4a7 7 0 0 0-7-7Z"/><path d="M12 3v6m-7 1h14"/>',
    headphone: '<path d="M3 13v-1a9 9 0 0 1 18 0v1"/><rect x="3" y="12" width="5" height="8" rx="2"/><rect x="16" y="12" width="5" height="8" rx="2"/>',
    webcam: '<rect x="3" y="6" width="18" height="13" rx="3"/><circle cx="12" cy="12.5" r="3"/><path d="M8 6l1.5-2h5L16 6"/>',
    monitor: '<rect x="3" y="4" width="18" height="13" rx="2"/><path d="M8 21h8m-4-4v4"/>',
    ssd: '<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M8 8h8v8H8zM2 8h2m-2 4h2m-2 4h2m16-8h2m-2 4h2m-2 4h2"/>',
    hdd: '<rect x="3" y="5" width="18" height="14" rx="3"/><circle cx="12" cy="12" r="4"/><path d="m14.8 14.8 2.4 2.4"/>',
    other: '<path d="M4 7h16v13H4zM8 7V4h8v3M8 12h8m-8 4h5"/>',
  };
  function createInventoryCategoryCard({ category, label, available, total, detail }) {
    const currentCategory = $('inventoryCategoryFilter').value;
    const selected = category === 'all' ? !currentCategory : currentCategory === category;
    const card = document.createElement('button');
    card.type = 'button';
    card.className = `inventory-category-card${selected ? ' is-selected' : ''}`;
    card.dataset.category = category;
    card.setAttribute('aria-pressed', String(selected));
    card.setAttribute('aria-label', `Filter by ${label}: ${number(available)} available of ${number(total)} total`);

    const top = document.createElement('span');
    top.className = 'inventory-category-top';
    const icon = document.createElement('span');
    icon.className = 'inventory-category-icon';
    icon.setAttribute('aria-hidden', 'true');
    icon.innerHTML = `<svg viewBox="0 0 24 24">${inventoryCategoryIcons[category] || inventoryCategoryIcons.other}</svg>`;
    const title = document.createElement('span');
    title.className = 'inventory-category-title';
    title.textContent = label;
    const count = document.createElement('span');
    count.className = 'inventory-category-count';
    count.textContent = `${number(total)} total`;
    top.append(icon, title, count);

    const balance = document.createElement('span');
    balance.className = 'inventory-category-balance';
    const availableNumber = document.createElement('strong');
    availableNumber.textContent = number(available);
    const availableLabel = document.createElement('span');
    availableLabel.textContent = 'available';
    balance.append(availableNumber, availableLabel);

    const meter = document.createElement('span');
    meter.className = 'inventory-category-meter';
    meter.setAttribute('aria-hidden', 'true');
    const fill = document.createElement('span');
    fill.style.width = `${total ? Math.round((available / total) * 100) : 0}%`;
    meter.append(fill);

    const footer = document.createElement('span');
    footer.className = 'inventory-category-detail';
    footer.textContent = detail;
    card.append(top, balance, meter, footer);
    card.addEventListener('click', () => {
      $('inventoryCategoryFilter').value = category === 'all' ? '' : category;
      if (currentInventoryPath !== inventoryViewRoutes.equipment) {
        showInventoryView('equipment');
        return;
      }
      loadInventory();
      $('inventoryItemsHeading').scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
    return card;
  }
  function renderAdminOverview() {
    const overview = inventoryAdminSnapshot || inventory;
    const categories = [
      ['keyboard', 'Keyboards'],
      ['mouse', 'Mice'],
      ['headphone', 'Headphones'],
      ['webcam', 'Webcams'],
      ['monitor', 'Monitors'],
      ['ssd', 'SSDs'],
      ['hdd', 'HDDs'],
      ['other', 'Other equipment'],
    ];
    const breakdown = $('inventoryCategoryBreakdown');
    if (breakdown) {
      breakdown.replaceChildren();
      const allItems = overview.items;
      const allTotal = allItems.reduce((sum, item) => sum + item.total_quantity, 0);
      const allAvailable = allItems.reduce((sum, item) => sum + item.available_quantity, 0);
      breakdown.append(createInventoryCategoryCard({ category: 'all', label: 'All equipment', available: allAvailable, total: allTotal, detail: `${number(allItems.length)} equipment records` }));
      categories.forEach(([category, label]) => {
      const rows = overview.items.filter((item) => item.category === category);
      const total = rows.reduce((sum, item) => sum + item.total_quantity, 0);
      const available = rows.reduce((sum, item) => sum + item.available_quantity, 0);
      const recordLabel = rows.length === 1 ? 'stock record' : 'stock records';
      breakdown.append(createInventoryCategoryCard({ category, label, available, total, detail: `${number(rows.length)} ${recordLabel}` }));
      });
      [['laptop', 'Laptops'], ['pc', 'Desktop PCs']].forEach(([category, label]) => {
        const devices = overview.items.filter((item) => item.category === category);
        const total = devices.reduce((sum, item) => sum + item.total_quantity, 0);
        const available = devices.reduce((sum, item) => sum + item.available_quantity, 0);
        const permanent = overview.issues.filter((issue) => issue.category === category && issue.assignment_type === 'permanent');
        const temporary = overview.issues.filter((issue) => issue.category === category && issue.assignment_type === 'temporary');
        breakdown.append(createInventoryCategoryCard({
          category,
          label: `${label} · individually tracked`,
          available,
          total,
          detail: `${permanent.length} permanent · ${temporary.length} temporary`,
        }));
      });
    }

    if (!$('inventoryAdminOverview')) return;
    const lowStock = overview.items.filter((item) => !item.is_serialized && item.minimum_stock > 0 && item.available_quantity <= item.minimum_stock);
    const overdueLoans = overview.issues.filter((issue) => issue.assignment_type === 'temporary' && issue.due_date && issue.due_date < todayDhaka() && issue.quantity > issue.returned_quantity);

    const lowStockList = $('inventoryLowStockList');
    lowStockList.replaceChildren();
    lowStock.forEach((item) => {
      const row = document.createElement('article');
      row.className = 'flex flex-wrap items-center gap-3 rounded-xl border border-amber-200 bg-amber-50/70 p-3';
      const details = document.createElement('div');
      details.className = 'mr-auto min-w-0';
      const name = document.createElement('strong');
      name.className = 'block break-words text-sm text-slate-900';
      name.textContent = item.name;
      const count = document.createElement('span');
      count.className = 'mt-1 block text-xs text-slate-600';
      count.textContent = number(item.available_quantity) + ' available · reorder at ' + number(item.minimum_stock);
      details.append(name, count);
      const action = document.createElement('button');
      action.type = 'button';
      action.className = 'rounded-lg border border-amber-300 bg-white px-3 py-2 text-xs font-bold text-amber-900 hover:bg-amber-100';
      action.textContent = 'Receive stock';
      action.addEventListener('click', () => revealAdminForm('inventoryStockForm', item.id));
      row.append(details, action);
      lowStockList.append(row);
    });
    $('inventoryLowStockEmpty').classList.toggle('hidden', lowStock.length > 0);

    const overdueList = $('inventoryOverdueList');
    overdueList.replaceChildren();
    overdueLoans.forEach((issue) => {
      const row = document.createElement('article');
      row.className = 'rounded-xl border border-rose-200 bg-rose-50/70 p-3';
      const name = document.createElement('strong');
      name.className = 'block break-words text-sm text-slate-900';
      name.textContent = issue.item_name + (issue.asset_tag ? ' · ' + issue.asset_tag : '');
      const details = document.createElement('p');
      details.className = 'mt-1 text-xs leading-5 text-slate-600';
      details.textContent = issue.employee_name + ' · ' + number(issue.quantity - issue.returned_quantity) + ' still out · return date ' + formatDate(issue.due_date);
      row.append(name, details);
      overdueList.append(row);
    });
    $('inventoryOverdueEmpty').classList.toggle('hidden', overdueLoans.length > 0);

    const today = todayDhaka();
    const warrantyDeadline = new Date(`${today}T00:00:00Z`);
    warrantyDeadline.setUTCDate(warrantyDeadline.getUTCDate() + 30);
    const deadline = warrantyDeadline.toISOString().slice(0, 10);
    const warrantyItems = overview.items
      .filter((item) => item.warranty_expiry && item.warranty_expiry <= deadline)
      .sort((left, right) => left.warranty_expiry.localeCompare(right.warranty_expiry));
    const warrantyList = $('inventoryWarrantyList');
    warrantyList.replaceChildren();
    warrantyItems.forEach((item) => {
      const expired = item.warranty_expiry < today;
      const row = document.createElement('article');
      row.className = 'flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 p-3';
      const detail = document.createElement('div');
      detail.className = 'mr-auto min-w-0';
      const name = document.createElement('strong');
      name.className = 'block break-words text-sm text-slate-900';
      name.textContent = item.name + (item.asset_tag ? ` · ${item.asset_tag}` : '');
      const meta = document.createElement('span');
      meta.className = 'mt-1 block text-xs text-slate-600';
      meta.textContent = `${categoryNames[item.category] || item.category}${item.supplier ? ` · ${item.supplier}` : ''} · Warranty ${formatDate(item.warranty_expiry)}`;
      detail.append(name, meta);
      const badge = document.createElement('span');
      badge.className = `rounded-full px-2.5 py-1 text-xs font-bold ${expired ? 'bg-rose-50 text-rose-700' : 'bg-amber-50 text-amber-800'}`;
      badge.textContent = expired ? 'Expired' : 'Due soon';
      row.append(detail, badge);
      warrantyList.append(row);
    });
    $('inventoryWarrantyEmpty').classList.toggle('hidden', warrantyItems.length > 0);
  }
  function revealAdminForm(formId, itemId = '', category = '') {
    if (!isInventoryAdminPage) {
      const itemQuery = itemId ? '?item_id=' + encodeURIComponent(itemId) : '';
      window.location.assign('/admin/inventory' + itemQuery);
      return;
    }
    showInventoryView('admin');
    const panel = $('inventoryAdminPanel');
    panel.open = true;
    document.querySelectorAll('#inventoryAdminPanel form[data-managers]').forEach((form) => {
      form.classList.toggle('hidden', form.id !== formId);
    });
    if (formId === 'inventoryItemForm') {
      const form = $('inventoryItemForm');
      form.reset();
      form.dataset.editId = '';
      form.querySelector('h3').textContent = 'Register item';
      form.querySelector('button[type="submit"]').textContent = 'Register item';
      $('inventoryNewCategory').disabled = false;
      $('inventoryInitialQuantity').disabled = false;
      $('inventoryItemForm').dataset.selectedCategory = '';
      $('inventoryNewCategory').value = category || 'keyboard';
      $('inventoryNewCategory').dispatchEvent(new Event('change'));
    }
    if (itemId) $('inventoryStockItem').value = String(itemId);
    if (category) {
      $('inventoryNewCategory').value = category;
      $('inventoryNewCategory').dispatchEvent(new Event('change'));
    }
    window.requestAnimationFrame(() => {
      const form = $(formId);
      form.scrollIntoView({ behavior: 'smooth', block: 'center' });
      const target = formId === 'inventoryStockForm' ? form.elements.namedItem('quantity') : form.elements.namedItem('category');
      target?.focus({ preventScroll: true });
    });
  }
  function editInventoryItem(item) {
    revealAdminForm('inventoryItemForm', '', item.category);
    const form = $('inventoryItemForm');
    form.dataset.editId = String(item.id);
    for (const [name, value] of Object.entries({
      name: item.name, manufacturer: item.manufacturer, model: item.model, sku: item.sku,
      condition: item.condition || 'good', supplier: item.supplier, purchase_date: item.purchase_date, warranty_expiry: item.warranty_expiry,
      total_quantity: item.total_quantity, minimum_stock: item.minimum_stock, asset_tag: item.asset_tag,
      serial_number: item.serial_number, notes: item.notes,
    })) form.elements.namedItem(name).value = value ?? '';
    $('inventoryNewCategory').value = item.category;
    $('inventoryNewCategory').disabled = true;
    $('inventoryInitialQuantity').disabled = true;
    form.elements.namedItem('minimum_stock').disabled = true;
    form.querySelector('h3').textContent = 'Edit equipment details';
    form.querySelector('button[type="submit"]').textContent = 'Save details';
    form.scrollIntoView({ behavior: 'smooth', block: 'center' });
    form.elements.namedItem('supplier').focus({ preventScroll: true });
  }
  async function loadInventory() {
    const requestSequence = ++inventoryRequestSequence;
    const params = new URLSearchParams();
    const query = $('inventorySearch').value.trim();
    if (query) params.set('q', query);
    if ($('inventoryCategoryFilter').value) params.set('category', $('inventoryCategoryFilter').value);
    const refresh = $('inventoryRefresh');
    refresh.disabled = true;
    refresh.textContent = 'Loading…';
    setError();
    try {
      const queryString = params.toString();
      const overviewURL = '/api/platform/inventory' + (queryString ? '?' + queryString : '');
      const [overview, fullCatalog] = queryString
        ? await Promise.all([api(overviewURL), api('/api/platform/inventory')])
        : [await api(overviewURL), null];
      if (requestSequence !== inventoryRequestSequence) return;
      inventory = overview;
      inventoryAdminSnapshot = queryString && Array.isArray(fullCatalog?.items) ? fullCatalog : overview;
      stockCatalogItems = Array.isArray(fullCatalog?.items) ? fullCatalog.items : (inventory.items || []);
      setSummary(inventory.summary);
      renderItems();
      renderIssues();
      renderLaptopDashboard();
      fillLaptopAssignmentOptions();
      if (currentInventoryPath === inventoryViewRoutes.history) void loadInventoryHistory();
      renderAdminOverview();
      if (isInventoryAdminPage && !loadInventory.prefillApplied) {
        const itemId = new URLSearchParams(location.search).get('item_id');
        if (itemId && stockCatalogItems.some((item) => String(item.id) === itemId && !item.is_serialized)) {
          loadInventory.prefillApplied = true;
          revealAdminForm('inventoryStockForm', itemId);
        }
      }
    } catch (error) {
      if (requestSequence !== inventoryRequestSequence) return;
      setError(error.message || 'Inventory could not be loaded.');
      $('inventoryStockSummary').textContent = 'Inventory could not be loaded.';
    } finally {
      if (requestSequence === inventoryRequestSequence) {
        refresh.disabled = false;
        refresh.textContent = '↻ Refresh';
      }
    }
  }
  const inventoryCategoryLabels = { laptop: 'Laptop', pc: 'Desktop PC', monitor: 'Monitor', keyboard: 'Keyboard', mouse: 'Mouse', headphone: 'Headphone', webcam: 'Webcam', ssd: 'SSD', hdd: 'HDD', other: 'Other' };
  const inventoryCategoryAliases = {
    laptop: ['laptop', 'notebook', 'ল্যাপটপ'],
    keyboard: ['keyboard', 'keyboards', 'কিবোর্ড'],
    mouse: ['mouse', 'mice', 'মাউস'],
    headphone: ['headphone', 'headphones', 'headset', 'হেডফোন', 'হেডসেট'],
    webcam: ['webcam', 'web cam', 'camera', 'ওয়েবক্যাম', 'ওয়েবক্যাম', 'ক্যামেরা'],
    pc: ['desktop pc', 'desktop computer', 'personal computer', 'computer', 'computers', 'desktop', 'pcs', 'pc'],
    monitor: ['monitor', 'monitors', 'display', 'screen'],
    ssd: ['ssd', 'ssds', 'solid state drive', 'solid state disk'],
    hdd: ['hdd', 'hdds', 'hard drive', 'hard drives', 'hard disk', 'hard disks'],
  };
  let assistantBusy = false;
  function assistantMessage(message, type = 'bot') {
    const bubble = document.createElement('p');
    bubble.className = `inventory-assistant-bubble inventory-assistant-${type}`;
    bubble.textContent = message;
    $('inventoryAssistantMessages').append(bubble);
    $('inventoryAssistantMessages').scrollTop = $('inventoryAssistantMessages').scrollHeight;
  }
  function normalizeInventoryDigits(value) {
    return String(value ?? '').replace(/[০-৯]/g, (digit) => String('০১২৩৪৫৬৭৮৯'.indexOf(digit)));
  }
  function normalizeInventoryName(value) {
    return String(value ?? '').toLocaleLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim().replace(/\s+/g, ' ');
  }
  function parseInventoryText(message) {
    const normalized = normalizeInventoryDigits(message).toLocaleLowerCase().trim();
    if (!normalized) throw new Error('Type the item name and amount, or attach a photo.');
    if (/\b(issue|issued|assign|assigned|give|deliver|return)\b|দাও|দিলাম|বরাদ্দ|ফেরত/i.test(normalized)) {
      throw new Error('This entry assistant adds stock. To give an item to an employee, use “Issue to employee” on its item card.');
    }
    const stockIntent = /\b(add|stock|restock|received|receive|register|record|entry|put)\b|স্টকে|স্টক|মজুদ|যোগ|করো|করুন|এন্ট্রি/i.test(normalized);
    let category = 'other';
    let aliases = [];
    for (const [key, terms] of Object.entries(inventoryCategoryAliases)) {
      const term = terms.find((value) => normalized.includes(value));
      if (term) { category = key; aliases = terms; break; }
    }
    const quantityMatch = normalized.match(/\b(?:qty|quantity|count|stock|পরিমাণ)\s*[:=]?\s*(\d+)/i)
      || normalized.match(/(?:^|\s)(\d+)\s*(?:pcs?|pieces?|units?|items?|nos?\.?|sets?|ta|ti|টা|টি|পিস|সংখ্যা)(?=\s|$|[,.;])/i)
      || normalized.match(/^\s*(\d+)(?=\s|$)/)
      || normalized.match(/\s(\d+)\s*$/);
    const quantityWords = { ek: 1, ekta: 1, duita: 2, dui: 2, duto: 2, tin: 3, tinti: 3, char: 4, pach: 5, panch: 5, 'এক': 1, 'একটা': 1, 'একটি': 1, 'দুই': 2, 'দুইটা': 2, 'দুটো': 2, 'তিন': 3, 'তিনটা': 3, 'তিনটি': 3, 'চার': 4, 'চারটা': 4, 'পাঁচ': 5, 'পাঁচটা': 5 };
    const verbalQuantityMatch = normalized.match(new RegExp(`(?:^|\\s)(${Object.keys(quantityWords).sort((a, b) => b.length - a.length).join('|')})(?=\\s|$)`, 'i'));
    const quantity = quantityMatch ? Number(quantityMatch[1]) : verbalQuantityMatch ? quantityWords[verbalQuantityMatch[1]] : 1;
    const hasQuantity = Boolean(quantityMatch || verbalQuantityMatch);
    if (!Number.isSafeInteger(quantity) || quantity < 1 || quantity > 1000000) throw new Error('Quantity must be between 1 and 1,000,000.');
    const assetTagMatch = String(message).match(/(?:asset\s*tag|tag|ট্যাগ)\s*[:#-]?\s*([A-Za-z0-9][A-Za-z0-9-]{2,59})/i);
    const serialMatch = String(message).match(/(?:serial(?:\s*(?:number|no\.?))?|সিরিয়াল)\s*[:#-]?\s*([A-Za-z0-9][A-Za-z0-9-]{2,119})/i);
    let descriptor = normalized;
    descriptor = descriptor.replace(/\b(?:qty|quantity|count|stock|inventory|please|add|added|adding|restock|received|receive|register|registered|entry|new|need|want|some|my|i|a|amar|amr|er|e|to|in|the|and|of|for|pcs?|pieces?|units?|items?|nos?\.?|sets?|ta|ti|koro|korun|kore|din|pc)\b/gi, ' ');
    descriptor = descriptor.replace(/একটি|একটা|এক|দুইটা|দুটো|দুই|তিনটি|তিনটা|তিন|চারটা|চার|পাঁচটা|পাঁচ/g, ' ');
    descriptor = descriptor.replace(/(?:^|\s)\d+\s*(?:pcs?|pieces?|units?|items?|nos?\.?|sets?|ta|ti|টা|টি|পিস|সংখ্যা)?(?=\s|$|[,.;])/gi, ' ');
    descriptor = descriptor.replace(/(?:asset\s*tag|serial(?:\s*(?:number|no\.?))?|tag|ট্যাগ|সিরিয়াল)\s*[:#-]?\s*[a-z0-9][a-z0-9-]*/gi, ' ');
    descriptor = descriptor.replace(/স্টকে|স্টক|মজুদ|যোগ|করো|করুন|করে|দিয়ে|দেওয়া|এন্ট্রি|পিস|সংখ্যা/g, ' ');
    [...aliases].sort((left, right) => right.length - left.length).forEach((term) => { descriptor = descriptor.replaceAll(term, ' '); });
    descriptor = descriptor.replace(/[^\p{L}\p{N}]+/gu, ' ').trim().replace(/\s+/g, ' ');
    const titleWords = descriptor ? descriptor.split(' ').map((word) => word ? word[0].toLocaleUpperCase() + word.slice(1) : '').join(' ') : '';
    if ((!stockIntent && !hasQuantity && !titleWords) || (category === 'other' && !stockIntent && !hasQuantity)) {
      throw new Error('Tell me the item and amount, for example “10 keyboards received” or “add 3 monitors to stock”.');
    }
    const itemName = (titleWords ? (category === 'other' ? titleWords : `${titleWords} ${inventoryCategoryLabels[category]}`) : inventoryCategoryLabels[category]).slice(0, 160);
    if (isSerializedCategory(category) && (quantity !== 1 || !assetTagMatch)) {
      const example = category === 'pc' ? 'Dell PC, asset tag PC-001' : 'Dell laptop, asset tag LAP-001';
      throw new Error(`For a ${category === 'pc' ? 'PC' : 'laptop'}, send one device at a time and include its asset tag (example: “${example}”).`);
    }
    return {
      category, name: itemName, quantity,
      asset_tag: assetTagMatch ? assetTagMatch[1].toUpperCase() : '',
      serial_number: serialMatch ? serialMatch[1].toUpperCase() : '',
      minimum_stock: isSerializedCategory(category) ? 0 : 2,
      hasSpecificName: Boolean(titleWords),
      normalizedMessage: normalizeInventoryName(normalized),
    };
  }
  function findAssistantStockItem(parsed, items = inventory.items) {
    if (isSerializedCategory(parsed.category)) return null;
    const candidates = items.filter((item) => item.category === parsed.category && !item.is_serialized);
    const name = normalizeInventoryName(parsed.name);
    const exact = candidates.filter((item) => normalizeInventoryName(item.name) === name || parsed.normalizedMessage.includes(normalizeInventoryName(item.name)));
    if (exact.length === 1) return exact[0];
    if (exact.length > 1) throw new Error('More than one stock record matches that name. Include the model or choose an item card below.');
    if (!parsed.hasSpecificName && candidates.length === 1) return candidates[0];
    if (!parsed.hasSpecificName && candidates.length > 1) throw new Error(`There are several ${parsed.category} records. Include the item model/name so I update the right one.`);
    return null;
  }
  async function submitInventoryText(message) {
    const parsed = parseInventoryText(message);
    const current = await api('/api/platform/inventory');
    const existing = findAssistantStockItem(parsed, Array.isArray(current.items) ? current.items : []);
    if (existing) {
      const data = await api(`/api/platform/inventory/items/${existing.id}/stock`, { method: 'POST', body: JSON.stringify({ quantity: parsed.quantity, notes: 'Added via inventory entry assistant.' }) });
      return `Added ${number(parsed.quantity)} unit(s) to ${data.item.name}. Available now: ${number(data.item.available_quantity)}.`;
    }
    const data = await api('/api/platform/inventory/items', { method: 'POST', body: JSON.stringify({
      name: parsed.name, category: parsed.category, manufacturer: '', model: '', sku: '',
      asset_tag: parsed.asset_tag, serial_number: parsed.serial_number,
      total_quantity: parsed.quantity, minimum_stock: parsed.minimum_stock,
      notes: 'Registered via inventory entry assistant.',
    }) });
    return `Added ${data.item.name} to inventory with ${number(data.item.total_quantity)} unit(s).`;
  }
  async function submitInventoryImage(file, note) {
    if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) throw new Error('Choose a JPG, PNG, or WebP photo.');
    if (file.size > 8 * 1024 * 1024) throw new Error('Choose a photo smaller than 8 MB.');
    const form = new FormData();
    form.append('image', file, file.name);
    if (note) form.append('note', note);
    const response = await fetch('/api/platform/inventory/assistant/image', { method: 'POST', body: form, cache: 'no-store' });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || 'The photo could not be added to inventory.');
    return data.reply || `Added ${data.item?.name || 'the detected item'} to inventory.`;
  }
  $('inventoryAssistantImage').addEventListener('change', () => {
    const file = $('inventoryAssistantImage').files?.[0];
    const label = $('inventoryAssistantImageName');
    label.textContent = file ? `Photo: ${file.name}` : '';
    label.classList.toggle('hidden', !file);
  });
  $('inventoryAssistantForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    if (assistantBusy) return;
    if (!canManage) {
      assistantMessage('Inventory entry is available to admin and manager accounts. Ask an admin to add the item.', 'bot');
      return;
    }
    const text = $('inventoryAssistantInput').value.trim();
    const file = $('inventoryAssistantImage').files?.[0];
    if (!text && !file) {
      assistantMessage('Type an item/quantity or attach a photo first.', 'bot');
      $('inventoryAssistantInput').focus();
      return;
    }
    assistantBusy = true;
    $('inventoryAssistantSend').disabled = true;
    $('inventoryAssistantSend').textContent = file ? 'Reading photo…' : 'Adding…';
    assistantMessage(text || `Photo: ${file.name}`, 'user');
    try {
      const reply = file ? await submitInventoryImage(file, text) : await submitInventoryText(text);
      assistantMessage(reply, 'bot');
      $('inventoryAssistantInput').value = '';
      $('inventoryAssistantImage').value = '';
      $('inventoryAssistantImageName').textContent = '';
      $('inventoryAssistantImageName').classList.add('hidden');
      await loadInventory();
      notifyInventoryChanged();
    } catch (error) {
      assistantMessage(error.message || 'Inventory entry could not be added.', 'error');
    } finally {
      assistantBusy = false;
      $('inventoryAssistantSend').disabled = !canManage;
      $('inventoryAssistantSend').textContent = 'Add entry ↑';
    }
  });
  $('inventoryAssistantInput').addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      $('inventoryAssistantForm').requestSubmit();
    }
  });
  function openIssue(item) {
    $('inventoryIssueForm').reset();
    selectedInventoryEmployee = null;
    $('inventoryLaptopSelectField')?.classList.add('hidden');
    if ($('inventoryLaptopItem')) $('inventoryLaptopItem').required = false;
    $('inventoryAssignmentTypeField')?.classList.remove('hidden');
    $('inventoryIssueQuantityField')?.classList.remove('hidden');
    $('inventoryIssueCancel').classList.remove('hidden');
    $('inventoryIssueSubmit').disabled = false;
    $('inventoryIssueSubmit').textContent = 'Confirm issue';
    $('inventoryIssueWorkspace').dataset.laptopAssignmentMode = '';
    $('inventoryIssueItemId').value = String(item.id);
    $('inventoryIssueItemLabel').textContent = `${item.name}${item.asset_tag ? ` · ${item.asset_tag}` : ''} · ${item.available_quantity} available`;
    const isComputer = isSerializedCategory(item.category);
    $('inventoryIssueHeading').textContent = isComputer ? `Assign or loan a ${item.category === 'pc' ? 'PC' : 'laptop'}` : 'Issue equipment to an employee';
    const assignmentType = $('inventoryAssignmentType');
    assignmentType.replaceChildren(
      new Option(isComputer ? `Permanent ${item.category === 'pc' ? 'PC' : 'laptop'}` : 'Permanent assignment', 'permanent'),
      new Option(isComputer ? `Temporary ${item.category === 'pc' ? 'PC' : 'laptop'} loan` : 'Temporary loan', 'temporary'),
    );
    const quantity = $('inventoryIssueQuantity');
    quantity.min = '1';
    quantity.max = String(item.available_quantity);
    quantity.value = item.is_serialized ? '1' : '1';
    quantity.disabled = item.is_serialized;
    $('inventoryIssueWorkspace').classList.remove('hidden');
    $('inventoryDueDate').min = todayDhaka();
    updateDueDateVisibility();
    $('inventoryIssueWorkspace').scrollIntoView({ behavior: 'smooth', block: 'center' });
    $('inventoryEmployeeName').focus({ preventScroll: true });
  }
  function closeIssue() {
    $('inventoryIssueWorkspace').classList.add('hidden');
    hideEmployeeSuggestions();
    $('inventoryIssueForm').reset();
    selectedInventoryEmployee = null;
  }
  function updateDueDateVisibility() {
    const temporary = $('inventoryAssignmentType').value === 'temporary';
    $('inventoryDueDateField').classList.toggle('hidden', !temporary);
    $('inventoryDueDate').required = temporary;
    if (!temporary) $('inventoryDueDate').value = '';
    updateLaptopIssueButtonText();
  }
  function hideEmployeeSuggestions() {
    const box = $('inventoryEmployeeSuggestions');
    box.classList.add('hidden');
    box.replaceChildren();
    $('inventoryEmployeeName').setAttribute('aria-expanded', 'false');
    employeeMatches = [];
    employeeActiveIndex = -1;
  }
  function chooseEmployee(index) {
    const employee = employeeMatches[index];
    if (!employee) return;
    $('inventoryEmployeeName').value = employee.Name || '';
    $('inventoryEmployeeId').value = employee.EmployeeID || '';
    $('inventoryEmployeeDepartment').value = employee.Department || '';
    $('inventoryEmployeeEmail').value = employee.Email || '';
    $('inventoryEmployeePhone').value = employee.Phone || '';
    selectedInventoryEmployee = employee;
    hideEmployeeSuggestions();
    $('inventoryAssignmentType').focus();
  }
  async function searchEmployees() {
    const query = $('inventoryEmployeeName').value.trim();
    if (query.length < 2) {
      hideEmployeeSuggestions();
      return;
    }
    try {
      const data = await api('/api/search?q=' + encodeURIComponent(query));
      employeeMatches = Array.isArray(data.matches) ? data.matches.slice(0, 8) : [];
      const box = $('inventoryEmployeeSuggestions');
      box.replaceChildren();
      employeeMatches.forEach((employee, index) => {
        const button = document.createElement('button');
        button.type = 'button';
        button.role = 'option';
        button.className = 'block w-full rounded-lg px-3 py-2 text-left text-sm text-slate-800 hover:bg-teal-50';
        button.setAttribute('aria-selected', String(index === employeeActiveIndex));
        const name = document.createElement('strong');
        name.textContent = employee.Name || 'Employee';
        const details = document.createElement('small');
        details.className = 'ml-2 text-xs text-slate-500';
        details.textContent = [employee.EmployeeID ? `ID ${employee.EmployeeID}` : '', employee.Department || ''].filter(Boolean).join(' · ');
        button.append(name, details);
        button.addEventListener('mousedown', (event) => event.preventDefault());
        button.addEventListener('click', () => chooseEmployee(index));
        box.append(button);
      });
      if (!employeeMatches.length) {
        const empty = document.createElement('p');
        empty.className = 'px-3 py-2 text-xs text-slate-500';
        empty.textContent = 'No employee found. Search by name or employee ID, then choose a directory result.';
        box.append(empty);
      }
      box.classList.remove('hidden');
      $('inventoryEmployeeName').setAttribute('aria-expanded', 'true');
    } catch (_) {
      hideEmployeeSuggestions();
    }
  }
  function updateEmployeeActive(index) {
    if (!employeeMatches.length) return;
    employeeActiveIndex = (index + employeeMatches.length) % employeeMatches.length;
    $('inventoryEmployeeSuggestions').querySelectorAll('[role="option"]').forEach((option, optionIndex) => {
      option.setAttribute('aria-selected', String(optionIndex === employeeActiveIndex));
      if (optionIndex === employeeActiveIndex) option.scrollIntoView({ block: 'nearest' });
    });
  }

  function openTransfer(issue) {
    inventoryTransferReturnFocus = document.activeElement;
    $('inventoryTransferForm').reset();
    $('inventoryTransferIssueId').value = String(issue.id);
    $('inventoryTransferItem').textContent = `${issue.item_name}${issue.asset_tag ? ` · ${issue.asset_tag}` : ''} · currently with ${issue.employee_name}`;
    $('inventoryTransferWorkspace').classList.remove('hidden');
    $('inventoryTransferWorkspace').classList.add('flex');
    transferSelectedEmployee = null;
    transferEmployeeMatches = [];
    transferEmployeeActiveIndex = -1;
    $('inventoryTransferName').focus();
  }
  function closeTransfer() {
    $('inventoryTransferWorkspace').classList.add('hidden');
    $('inventoryTransferWorkspace').classList.remove('flex');
    $('inventoryTransferForm').reset();
    $('inventoryTransferSuggestions').replaceChildren();
    $('inventoryTransferSuggestions').classList.add('hidden');
    $('inventoryTransferName').setAttribute('aria-expanded', 'false');
    transferSelectedEmployee = null;
    transferEmployeeMatches = [];
    transferEmployeeActiveIndex = -1;
    if (inventoryTransferReturnFocus?.isConnected) inventoryTransferReturnFocus.focus();
    inventoryTransferReturnFocus = null;
  }
  function chooseTransferEmployee(index) {
    const employee = transferEmployeeMatches[index];
    if (!employee) return;
    transferSelectedEmployee = employee;
    $('inventoryTransferName').value = employee.Name || '';
    $('inventoryTransferEmployeeId').value = employee.EmployeeID || '';
    $('inventoryTransferPhone').value = employee.Phone || '';
    $('inventoryTransferDepartment').value = employee.Department || '';
    $('inventoryTransferSuggestions').replaceChildren();
    $('inventoryTransferSuggestions').classList.add('hidden');
    $('inventoryTransferName').setAttribute('aria-expanded', 'false');
  }
  async function searchTransferEmployees() {
    const query = $('inventoryTransferName').value.trim();
    transferSelectedEmployee = null;
    $('inventoryTransferEmployeeId').value = '';
    $('inventoryTransferPhone').value = '';
    $('inventoryTransferDepartment').value = '';
    if (query.length < 2) {
      $('inventoryTransferSuggestions').replaceChildren();
      $('inventoryTransferSuggestions').classList.add('hidden');
      $('inventoryTransferName').setAttribute('aria-expanded', 'false');
      return;
    }
    try {
      const data = await api('/api/search?q=' + encodeURIComponent(query));
      transferEmployeeMatches = Array.isArray(data.matches) ? data.matches.slice(0, 8) : [];
      transferEmployeeActiveIndex = transferEmployeeMatches.length ? 0 : -1;
      const box = $('inventoryTransferSuggestions');
      box.replaceChildren();
      transferEmployeeMatches.forEach((employee, index) => {
        const option = document.createElement('button');
        option.type = 'button';
        option.setAttribute('role', 'option');
        option.setAttribute('aria-selected', String(index === 0));
        option.className = 'block w-full rounded-lg px-3 py-2 text-left text-sm text-slate-800 hover:bg-teal-50';
        const name = document.createElement('strong');
        name.textContent = employee.Name || 'Employee';
        const meta = document.createElement('small');
        meta.className = 'ml-2 text-xs text-slate-500';
        meta.textContent = [employee.EmployeeID ? `ID ${employee.EmployeeID}` : '', employee.Department || ''].filter(Boolean).join(' · ');
        option.append(name, meta);
        option.addEventListener('mousedown', (event) => event.preventDefault());
        option.addEventListener('click', () => chooseTransferEmployee(index));
        box.append(option);
      });
      if (!transferEmployeeMatches.length) {
        const empty = document.createElement('p');
        empty.className = 'px-3 py-2 text-xs text-slate-500';
        empty.textContent = 'No employee found. Choose a person from the employee directory.';
        box.append(empty);
      }
      box.classList.remove('hidden');
      $('inventoryTransferName').setAttribute('aria-expanded', 'true');
    } catch (_) {
      $('inventoryTransferSuggestions').classList.add('hidden');
    }
  }

  $('inventoryNewCategory').addEventListener('change', () => {
    const category = $('inventoryNewCategory').value;
    const previousCategory = $('inventoryItemForm').dataset.selectedCategory;
    if (previousCategory && previousCategory !== category) $('inventoryAssetTag').value = '';
    $('inventoryItemForm').dataset.selectedCategory = category;
    const serialized = isSerializedCategory(category);
    document.querySelectorAll('.inventory-serialized-field').forEach((field) => field.classList.toggle('hidden', !serialized));
    $('inventoryMinStockField').classList.toggle('hidden', serialized);
    $('inventoryAssetTag').required = serialized;
    $('inventoryAssetTag').placeholder = category === 'pc' ? 'e.g. PC-000123' : 'e.g. LAP-000123';
    $('inventoryInitialQuantity').value = '1';
    $('inventoryInitialQuantity').disabled = serialized;
    $('inventoryItemForm').elements.namedItem('minimum_stock').value = serialized ? '0' : '2';
    $('inventoryItemForm').elements.namedItem('minimum_stock').disabled = false;
    if (!serialized) $('inventoryAssetTag').value = '';
  });
  $('inventoryItemForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const button = form.querySelector('button[type="submit"], button:not([type])');
    if (!button) { setError('Register button is missing from this form. Refresh and try again.'); return; }
    const editId = form.dataset.editId || '';
    const editing = Boolean(editId);
    const values = Object.fromEntries(new FormData(form).entries());
    if (!editing) {
      values.total_quantity = isSerializedCategory($('inventoryNewCategory').value) ? 1 : Number(values.total_quantity);
      values.minimum_stock = Number(values.minimum_stock);
    }
    button.disabled = true;
    button.textContent = 'Registering…';
    setError();
    try {
      await api(editing ? `/api/platform/inventory/items/${encodeURIComponent(editId)}` : '/api/platform/inventory/items', { method: editing ? 'PUT' : 'POST', body: JSON.stringify(values) });
      form.reset();
      form.dataset.editId = '';
      form.dataset.selectedCategory = 'keyboard';
      $('inventoryNewCategory').disabled = false;
      form.elements.namedItem('minimum_stock').disabled = false;
      document.querySelectorAll('.inventory-serialized-field').forEach((field) => field.classList.add('hidden'));
      $('inventoryMinStockField').classList.remove('hidden');
      $('inventoryAssetTag').required = false;
      $('inventoryInitialQuantity').disabled = false;
      form.querySelector('h3').textContent = 'Register item';
      setNotice(editing ? 'Equipment details saved.' : (isSerializedCategory(values.category) ? 'Tagged computer registered as one individually tracked device.' : 'Inventory item and starting stock registered.'));
      await loadInventory();
      notifyInventoryChanged();
    } catch (error) {
      setError(error.message || 'Inventory item could not be registered.');
    } finally {
      button.disabled = false;
      button.textContent = editing ? 'Save details' : 'Register item';
    }
  });
  $('inventoryStockForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const button = form.querySelector('button[type="submit"], button:not([type])');
    if (!button) { setError('Add-stock button is missing from this form. Refresh and try again.'); return; }
    const itemId = $('inventoryStockItem').value;
    if (!itemId) {
      setError('Choose an inventory item first.');
      $('inventoryStockItem').focus();
      return;
    }
    const values = Object.fromEntries(new FormData(form).entries());
    values.quantity = Number(values.quantity);
    button.disabled = true;
    button.textContent = 'Saving…';
    setError();
    try {
      await api(`/api/platform/inventory/items/${itemId}/stock`, { method: 'POST', body: JSON.stringify(values) });
      form.reset();
      setNotice(`${number(values.quantity)} unit(s) added to stock.`);
      await loadInventory();
      notifyInventoryChanged();
    } catch (error) {
      setError(error.message || 'Stock could not be added.');
    } finally {
      button.disabled = false;
      button.textContent = 'Add received stock';
    }
  });
  $('inventoryIssueForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const button = $('inventoryIssueSubmit');
    const values = Object.fromEntries(new FormData(form).entries());
    const workspace = form.closest('#inventoryIssueWorkspace');
    const laptopMode = workspace?.dataset.laptopAssignmentMode || '';
    const quickLaptopMode = Boolean(laptopMode && workspace.dataset.quickLaptopMode === 'true');
    if (laptopMode && !quickLaptopMode && !values.item_id) {
      setError('Choose an available laptop before registering the assignment.');
      $('inventoryLaptopItem').focus();
      return;
    }
    if (quickLaptopMode && !$('inventoryQuickLaptopName').value.trim()) {
      setError('Enter the laptop name.');
      $('inventoryQuickLaptopName').focus();
      return;
    }
    if (!selectedInventoryEmployee) {
      setError('Search for and select an employee from the directory before issuing equipment.');
      $('inventoryEmployeeName').focus();
      return;
    }
    values.employee_name = selectedInventoryEmployee.Name || '';
    values.employee_id = selectedInventoryEmployee.EmployeeID || '';
    values.employee_phone = selectedInventoryEmployee.Phone || '';
    values.department = selectedInventoryEmployee.Department || '';
    values.item_id = quickLaptopMode ? 0 : Number(values.item_id);
    values.quantity = Number(values.quantity || 1);
    if (laptopMode === 'laptop-temporary' || laptopMode === 'laptop-permanent') {
      values.assignment_type = laptopMode === 'laptop-temporary' ? 'temporary' : 'permanent';
      values.quantity = 1;
    } else if (laptopMode === 'laptops-assign') {
      values.quantity = 1;
    }
    if (values.assignment_type === 'temporary' && values.due_date < todayDhaka()) {
      setError('Expected return date must be today or later.');
      $('inventoryDueDate').focus();
      return;
    }
    button.disabled = true;
    button.textContent = 'Recording issue…';
    setError();
    try {
      const quickItem = quickLaptopMode ? {
        name: $('inventoryQuickLaptopName').value.trim(),
        category: 'laptop',
        manufacturer: $('inventoryQuickLaptopManufacturer').value.trim(),
        model: $('inventoryQuickLaptopModel').value.trim(),
        asset_tag: $('inventoryQuickLaptopAssetTag').value.trim(),
        serial_number: $('inventoryQuickLaptopSerial').value.trim(),
        condition: 'good',
        total_quantity: 1,
        minimum_stock: 0,
      } : null;
      const result = await api(quickLaptopMode ? '/api/platform/inventory/laptops/issue' : '/api/platform/inventory/issues', {
        method: 'POST',
        body: JSON.stringify(quickLaptopMode ? { item: quickItem, issue: values } : values),
      });
      const issuedItemName = result.issue?.item_name || $('inventoryIssueItemLabel').textContent.split(' · ')[0] || 'Laptop';
      const assignedTag = quickLaptopMode && result.issue?.asset_tag ? ` · Tag ${result.issue.asset_tag}` : '';
      const isTemporaryAssignment = values.assignment_type === 'temporary';
      setNotice(`${issuedItemName}${assignedTag} ${isTemporaryAssignment ? 'loan registered for' : 'assigned to'} ${values.employee_name}.`);
      if (laptopMode) {
        form.reset();
        selectedInventoryEmployee = null;
        setQuickLaptopMode(false);
        $('inventoryIssueItemId').value = '';
        $('inventoryEmployeeId').value = '';
        $('inventoryEmployeeDepartment').value = '';
        $('inventoryIssueItemLabel').textContent = 'Choose an available tagged laptop below.';
        $('inventoryAssignmentType').value = laptopMode === 'laptop-temporary' ? 'temporary' : 'permanent';
        $('inventoryIssueQuantity').value = '1';
        $('inventoryDueDate').min = todayDhaka();
        updateDueDateVisibility();
      } else {
        closeIssue();
      }
      await loadInventory();
        notifyInventoryChanged();
    } catch (error) {
      setError(error.message || 'Inventory could not be issued.');
    } finally {
      const quickModeStillSelected = workspace?.dataset.quickLaptopMode === 'true';
      button.disabled = laptopMode ? (!quickModeStillSelected && !$('inventoryLaptopItem').value) : false;
      if (laptopMode) updateLaptopIssueButtonText();
      else button.textContent = 'Confirm issue';
    }
  });
  $('inventoryLaptopItem')?.addEventListener('change', updateLaptopAssignmentSelection);
  $('inventoryLaptopQuickAddToggle')?.addEventListener('click', () => setQuickLaptopMode(true));
  $('inventoryLaptopUseExisting')?.addEventListener('click', () => setQuickLaptopMode(false));
  $('inventoryAssignmentType').addEventListener('change', updateDueDateVisibility);
  $('inventoryIssueCancel').addEventListener('click', closeIssue);
  $('inventoryEmployeeName').addEventListener('input', () => {
    selectedInventoryEmployee = null;
    $('inventoryEmployeeId').value = '';
    $('inventoryEmployeeDepartment').value = '';
    $('inventoryEmployeeEmail').value = '';
    $('inventoryEmployeePhone').value = '';
    clearTimeout(employeeTimer);
    employeeTimer = window.setTimeout(searchEmployees, 220);
  });
  $('inventoryEmployeeName').addEventListener('keydown', (event) => {
    if (event.key === 'ArrowDown' && employeeMatches.length) {
      event.preventDefault();
      updateEmployeeActive(employeeActiveIndex + 1);
    } else if (event.key === 'ArrowUp' && employeeMatches.length) {
      event.preventDefault();
      updateEmployeeActive(employeeActiveIndex - 1);
    } else if ((event.key === 'Enter' || event.key === 'Tab') && employeeMatches.length) {
      if (event.key === 'Enter') event.preventDefault();
      chooseEmployee(employeeActiveIndex < 0 ? 0 : employeeActiveIndex);
    } else if (event.key === 'Escape') {
      hideEmployeeSuggestions();
    }
  });
  $('inventoryEmployeeName').addEventListener('blur', () => window.setTimeout(hideEmployeeSuggestions, 160));
  $('inventoryAdminRegisterAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm'));
  $('inventoryAdminLaptopAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm', '', 'laptop'));
  $('inventoryAdminPCAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm', '', 'pc'));
  $('inventoryAdminRestockAction')?.addEventListener('click', () => revealAdminForm('inventoryStockForm'));
  $('inventoryAdminRegisterPageAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm'));
  $('inventoryAdminLaptopPageAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm', '', 'laptop'));
  $('inventoryAdminPCPageAction')?.addEventListener('click', () => revealAdminForm('inventoryItemForm', '', 'pc'));
  $('inventoryAdminRestockPageAction')?.addEventListener('click', () => revealAdminForm('inventoryStockForm'));
  if (location.pathname.replace(/\/+$/, '') === '/admin/inventory') $('inventoryAdminPanel').open = true;
  $('inventoryCategoryFilter').addEventListener('change', loadInventory);
  $('inventorySearch').addEventListener('input', () => {
    clearTimeout(inventorySearchTimer);
    inventorySearchTimer = window.setTimeout(loadInventory, 240);
  });
  $('inventoryRefresh').addEventListener('click', loadInventory);
  $('inventoryHistorySearch').addEventListener('input', () => {
    window.clearTimeout(inventoryHistorySearchTimer);
    inventoryHistorySearchTimer = window.setTimeout(() => { inventoryHistoryOffset = 0; void loadInventoryHistory(); }, 220);
  });
  ['inventoryHistoryCategory', 'inventoryHistoryType', 'inventoryHistoryFrom', 'inventoryHistoryTo'].forEach((id) => {
    $(id).addEventListener('change', () => { inventoryHistoryOffset = 0; void loadInventoryHistory(); });
  });
  $('inventoryHistoryPrev').addEventListener('click', () => {
    inventoryHistoryOffset = Math.max(0, inventoryHistoryOffset - 25);
    void loadInventoryHistory();
  });
  $('inventoryHistoryNext').addEventListener('click', () => {
    inventoryHistoryOffset += 25;
    void loadInventoryHistory();
  });
  document.addEventListener('keydown', (event) => {
    const transferDialog = $('inventoryTransferWorkspace');
    const receiptDialog = $('laptopReceiptWorkspace');
    const dialog = transferDialog && !transferDialog.classList.contains('hidden') ? transferDialog
      : receiptDialog && !receiptDialog.classList.contains('hidden') ? receiptDialog : null;
    if (!dialog) return;
    if (event.key === 'Escape') {
      event.preventDefault();
      if (dialog === transferDialog) closeTransfer(); else closeLaptopReceiptConfirmation();
      return;
    }
    if (event.key !== 'Tab') return;
    const focusable = [...dialog.querySelectorAll('button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])')]
      .filter((item) => !item.hidden && item.getClientRects().length);
    if (!focusable.length) { event.preventDefault(); return; }
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (event.shiftKey && (document.activeElement === first || !dialog.contains(document.activeElement))) {
      event.preventDefault(); last.focus();
    } else if (!event.shiftKey && (document.activeElement === last || !dialog.contains(document.activeElement))) {
      event.preventDefault(); first.focus();
    }
  });
  $('inventoryTransferCancel').addEventListener('click', closeTransfer);
  $('inventoryTransferWorkspace').addEventListener('click', (event) => {
    if (event.target === $('inventoryTransferWorkspace')) closeTransfer();
  });
  $('inventoryTransferName').addEventListener('input', () => {
    transferSelectedEmployee = null;
    window.clearTimeout(transferEmployeeTimer);
    transferEmployeeTimer = window.setTimeout(searchTransferEmployees, 220);
  });
  $('inventoryTransferName').addEventListener('keydown', (event) => {
    if (event.key === 'ArrowDown' && transferEmployeeMatches.length) {
      event.preventDefault();
      transferEmployeeActiveIndex = (transferEmployeeActiveIndex + 1) % transferEmployeeMatches.length;
      $('inventoryTransferSuggestions').querySelectorAll('[role="option"]').forEach((option, index) => option.setAttribute('aria-selected', String(index === transferEmployeeActiveIndex)));
    } else if (event.key === 'ArrowUp' && transferEmployeeMatches.length) {
      event.preventDefault();
      transferEmployeeActiveIndex = (transferEmployeeActiveIndex - 1 + transferEmployeeMatches.length) % transferEmployeeMatches.length;
      $('inventoryTransferSuggestions').querySelectorAll('[role="option"]').forEach((option, index) => option.setAttribute('aria-selected', String(index === transferEmployeeActiveIndex)));
    } else if ((event.key === 'Enter' || event.key === 'Tab') && transferEmployeeMatches.length && !transferSelectedEmployee) {
      if (event.key === 'Enter') event.preventDefault();
      chooseTransferEmployee(transferEmployeeActiveIndex < 0 ? 0 : transferEmployeeActiveIndex);
    } else if (event.key === 'Escape') {
      closeTransfer();
    }
  });
  $('inventoryTransferForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!transferSelectedEmployee) {
      setError('Choose the recipient from the employee directory before transferring.');
      $('inventoryTransferName').focus();
      return;
    }
    const issueId = $('inventoryTransferIssueId').value;
    const button = $('inventoryTransferSubmit');
    button.disabled = true;
    button.textContent = 'Transferring…';
    try {
      await api(`/api/platform/inventory/issues/${encodeURIComponent(issueId)}/transfer`, {
        method: 'POST',
        body: JSON.stringify({ employee_name: transferSelectedEmployee.Name || '', employee_id: transferSelectedEmployee.EmployeeID || '', employee_phone: transferSelectedEmployee.Phone || '', department: transferSelectedEmployee.Department || '' }),
      });
      setNotice('Equipment responsibility transferred. Previous holder is preserved in history.');
      closeTransfer();
      await loadInventory();
      notifyInventoryChanged();
    } catch (error) {
      setError(error.message || 'Equipment could not be transferred.');
    } finally {
      button.disabled = false;
      button.textContent = 'Confirm transfer';
    }
  });
  window.addEventListener('inventory:refresh', loadInventory);
  if ($('laptopReceiptForm')) {
  $('laptopReceiptCancel').addEventListener('click', closeLaptopReceiptConfirmation);
  $('laptopReceiptCancelSecondary').addEventListener('click', closeLaptopReceiptConfirmation);
  $('laptopReceiptWorkspace').addEventListener('click', (event) => {
    if (event.target === $('laptopReceiptWorkspace')) closeLaptopReceiptConfirmation();
  });
  $('laptopReceiptForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const issueId = $('laptopReceiptWorkspace').dataset.issueId;
    const employeeName = $('laptopReceiptEmployeeName').value.trim();
    const button = $('laptopReceiptSubmit');
    if (!issueId || !employeeName) return;
    button.disabled = true;
    button.textContent = 'Confirming…';
    $('laptopReceiptError').textContent = '';
    $('laptopReceiptError').classList.add('hidden');
    try {
      await api(`/api/platform/inventory/issues/${encodeURIComponent(issueId)}/receive`, {
        method: 'POST',
        body: JSON.stringify({ receiver_name: employeeName, note: $('laptopReceiptNote').value.trim() }),
      });
      closeLaptopReceiptConfirmation();
      setNotice(`Laptop receipt recorded for ${employeeName}.`);
      await loadInventory();
      window.dispatchEvent(new Event('work-notifications:refresh'));
    } catch (error) {
      $('laptopReceiptError').textContent = error.message || 'Select an active IT team member from the suggestions.';
      $('laptopReceiptError').classList.remove('hidden');
    } finally {
      button.disabled = false;
      button.textContent = 'Confirm receipt';
    }
  });
  $('laptopReceiptEmployeeName').addEventListener('input', () => {
    clearTimeout(laptopReceiptSearchTimer);
    laptopReceiptActiveIndex = -1;
    laptopReceiptSearchTimer = window.setTimeout(searchLaptopReceiptEmployees, 220);
  });
  $('laptopReceiptEmployeeName').addEventListener('keydown', (event) => {
    if (event.key === 'ArrowDown' && laptopReceiptMatches.length) {
      event.preventDefault();
      laptopReceiptActiveIndex = (laptopReceiptActiveIndex + 1) % laptopReceiptMatches.length;
      $('laptopReceiptSuggestions').querySelectorAll('[role="option"]').forEach((option, index) => option.setAttribute('aria-selected', String(index === laptopReceiptActiveIndex)));
    } else if (event.key === 'ArrowUp' && laptopReceiptMatches.length) {
      event.preventDefault();
      laptopReceiptActiveIndex = (laptopReceiptActiveIndex - 1 + laptopReceiptMatches.length) % laptopReceiptMatches.length;
      $('laptopReceiptSuggestions').querySelectorAll('[role="option"]').forEach((option, index) => option.setAttribute('aria-selected', String(index === laptopReceiptActiveIndex)));
    } else if (event.key === 'Enter' && laptopReceiptMatches.length) {
      event.preventDefault();
      chooseLaptopReceiptEmployee(laptopReceiptActiveIndex < 0 ? 0 : laptopReceiptActiveIndex);
    } else if (event.key === 'Escape') {
      hideLaptopReceiptSuggestions();
    }
  });
  }
  $('inventoryLaptopMenu')?.querySelectorAll('[data-inventory-laptop-option]').forEach((link) => {
    link.addEventListener('click', () => { $('inventoryLaptopMenu').open = false; });
  });
  $('laptopDashboardAwaitingToggle')?.addEventListener('click', () => {
    document.querySelector('.inventory-laptop-dashboard-columns')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  });
  inventorySyncChannel?.addEventListener('message', (event) => { if (event.data === 'changed') loadInventory(); });
  window.addEventListener('storage', (event) => { if (event.key === inventorySyncKey) loadInventory(); });

  api('/api/auth/me').then((data) => {
    currentInventoryUser = data.user || null;
    canManage = ['admin', 'manager'].includes(data.user?.role);
    renderLaptopDashboard();
    showInventoryView(inventoryRouteViews[currentInventoryPath] || 'overview', false);
    document.querySelectorAll('#inventoryWorkspace [data-managers], #panel-inventory [data-managers]').forEach((form) => form.classList.toggle('hidden', !canManage));
    $('inventoryAssistantInput').disabled = !canManage;
    $('inventoryAssistantImage').disabled = !canManage;
    $('inventoryAssistantSend').disabled = !canManage;
    if (!canManage) $('inventoryAssistantInput').placeholder = 'Inventory entry requires an admin or manager account.';
  }).catch(() => { canManage = false; showInventoryView(inventoryRouteViews[currentInventoryPath] || 'overview', false); }).finally(loadInventory);
})();
