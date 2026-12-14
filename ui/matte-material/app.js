// Pack 05 · Matte Grain Architectural (2026) — Exact 1:1 12-Section Template Parity
// Almost-sharp 5px–6px corners, tactile sandblasted grain, zero Mac shortcuts.

const ICONS = {
  home: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 10.5L12 4l8 6.5V19a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 19v-8.5z"/></svg>`,
  folder: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M3.75 7A1.5 1.5 0 0 1 5.25 5.5h4.2l1.8 2h7.25A1.5 1.5 0 0 1 20 9v8.5A1.5 1.5 0 0 1 18.5 19h-13a1.5 1.5 0 0 1-1.75-1.5V7z"/></svg>`,
  play: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8.25"/><polygon points="10.25 8.75 15.75 12 10.25 15.25" fill="currentColor" stroke="none"/></svg>`,
  star: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3.75l2.35 4.76 5.25.77-3.8 3.7.9 5.23L12 15.74l-4.7 2.47.9-5.23-3.8-3.7 5.25-.77L12 3.75z"/></svg>`,
  search: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="6.5"/><path d="M19.25 19.25l-3.4-3.4"/></svg>`,
  plus: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>`,
  trash: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 7h14l-.85 11.25A1.5 1.5 0 0 1 16.65 20H7.35a1.5 1.5 0 0 1-1.5-1.75L5 7zM4 7h16M9.5 7V5.25A1.25 1.25 0 0 1 10.75 4h2.5A1.25 1.25 0 0 1 14.5 5.25V7"/></svg>`,
  share: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 14.5V4.5M8.25 8.25L12 4.5l3.75 3.75M5.25 12.5v5A1.5 1.5 0 0 0 6.75 19h10.5a1.5 1.5 0 0 0 1.5-1.5v-5"/></svg>`,
  copy: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><rect x="9.25" y="9.25" width="10" height="10" rx="1.5"/><path d="M6.25 14.75H5.25A1.5 1.5 0 0 1 3.75 13.25V5.25A1.5 1.5 0 0 1 5.25 3.75h8A1.5 1.5 0 0 1 14.75 5.25v1"/></svg>`,
  sliders: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M4.5 7.5h15M4.5 16.5h15"/><circle cx="15.5" cy="7.5" r="2.25"/><circle cx="8.5" cy="16.5" r="2.25"/></svg>`,
  layers: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 4l8 4.25L12 12.5 4 8.25 12 4zM4.25 12.5L12 16.75l7.75-4.25M4.25 16.25L12 20.5l7.75-4.25"/></svg>`,
  inbox: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 13.5l2-7.5h12l2 7.5v5A1.5 1.5 0 0 1 18.5 20h-13A1.5 1.5 0 0 1 4 18.5v-5zM4 13.5h4.5l1.5 2h4l1.5-2H20"/></svg>`,
  chevron: `<svg class="g-ico acc-chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9.5l6 6 6-6"/></svg>`,
  check: `<svg class="g-ico" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>`,
};

function buildKitMarkup() {
  return `
    <!-- 01 · Navigation -->
    <div class="kit-section">
      <div class="section-label">01 · Navigation</div>
      <div class="nav-row">
        <nav class="g-nav" data-nav aria-label="Navigation">
          <button type="button" class="g-nav-btn" aria-current="page">${ICONS.home}<span>Home</span></button>
          <button type="button" class="g-nav-btn">${ICONS.folder}<span>Projects</span></button>
          <button type="button" class="g-nav-btn">${ICONS.play}<span>Studio</span></button>
          <button type="button" class="g-nav-btn">${ICONS.star}<span>Saved</span></button>
        </nav>
        <button type="button" class="g-search-orb mc-tangerine" aria-label="Search">${ICONS.search}</button>
      </div>
    </div>

    <!-- 02 · Action Buttons & Icon Tiles -->
    <div class="kit-section">
      <div class="section-label">02 · Action Buttons &amp; Icons</div>
      <div class="btn-row">
        <button type="button" class="g-btn g-btn--primary">${ICONS.plus}<span>New Project</span></button>
        <button type="button" class="g-btn g-btn--matte">${ICONS.home}<span>Home</span></button>
        <button type="button" class="g-btn g-btn--danger">${ICONS.trash}<span>Delete</span></button>
        <button type="button" class="g-btn g-btn--ghost">Cancel</button>
        <button type="button" class="g-btn g-btn--matte" disabled>Archived</button>
      </div>
      <div class="btn-row">
        <button type="button" class="g-btn g-icon-btn mc-cobalt" aria-label="Home">${ICONS.home}</button>
        <button type="button" class="g-btn g-icon-btn mc-tangerine" aria-label="Projects">${ICONS.folder}</button>
        <button type="button" class="g-btn g-icon-btn mc-iris" aria-label="Share">${ICONS.share}</button>
        <button type="button" class="g-btn g-icon-btn mc-amber" aria-label="Duplicate">${ICONS.copy}</button>
        <button type="button" class="g-btn g-icon-btn mc-sky" aria-label="Settings">${ICONS.sliders}</button>
        <button type="button" class="g-btn g-btn--danger g-icon-btn" aria-label="Delete">${ICONS.trash}</button>
      </div>
    </div>

    <!-- 03 · Inputs & Controls -->
    <div class="kit-section">
      <div class="section-label">03 · Inputs &amp; Controls</div>
      <div class="search-row">
        <label class="g-search">
          ${ICONS.search}
          <input type="text" placeholder="Search projects, files, or commands..." />
        </label>
        <button type="button" class="g-btn g-btn--primary">${ICONS.search}<span>Search</span></button>
      </div>

      <div class="controls-inline">
        <div class="g-segment" data-segment role="group" aria-label="Range">
          <button type="button" class="g-seg-btn" aria-pressed="true">Day</button>
          <button type="button" class="g-seg-btn" aria-pressed="false">Week</button>
          <button type="button" class="g-seg-btn" aria-pressed="false">Month</button>
        </div>

        <div class="btn-row">
          <button type="button" class="g-switch" role="switch" aria-checked="true" aria-label="Auto Sync">
            <span class="g-switch-knob"></span>
          </button>
          <button type="button" class="g-switch" role="switch" aria-checked="false" aria-label="Compact Mode">
            <span class="g-switch-knob"></span>
          </button>
        </div>
      </div>

      <div class="slider-row">
        <input type="range" class="g-slider" min="0" max="100" value="72" data-slider aria-label="Grain Intensity" />
        <span class="card-sub" style="min-width:34px;text-align:right;font-variant-numeric:tabular-nums" data-slider-val>72%</span>
      </div>
    </div>

    <!-- 04 · Cards -->
    <div class="kit-section">
      <div class="section-label">04 · Cards</div>
      <div class="cards-grid">
        <article class="g-card mc-cobalt">
          <div class="card-top">
            <span class="card-kicker" style="color:inherit;opacity:0.8">Response Latency</span>
            <span class="g-badge mc-sky">-18%</span>
          </div>
          <div class="card-metric">14.2 ms</div>
          <div class="g-prog"><div class="g-prog-fill"></div></div>
        </article>

        <article class="g-card mc-amber">
          <div class="card-top">
            <span class="card-kicker" style="color:inherit;opacity:0.8">Active Sessions</span>
            <span class="g-badge mc-tangerine">Live</span>
          </div>
          <div class="card-metric">2,480</div>
          <div class="card-sub" style="color:inherit;opacity:0.75">Updated 2 seconds ago</div>
        </article>

        <article class="g-card g-card--wide">
          <div class="card-top" style="flex-wrap:wrap">
            <div class="item-left">
              <span class="item-tile mc-iris">${ICONS.layers}</span>
              <div>
                <div class="item-title">Design System · v2.4</div>
                <div class="card-sub">48 components · Modified 12m ago</div>
              </div>
            </div>
            <div class="btn-row">
              <button type="button" class="g-btn g-btn--matte g-btn--sm">Open</button>
              <button type="button" class="g-btn g-btn--danger g-btn--sm">${ICONS.trash}<span>Delete</span></button>
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- 05 · Dialog Sheet & Context Menu -->
    <div class="kit-section">
      <div class="section-label">05 · Dialog Sheet &amp; Context Menu</div>
      <div class="bottom-cards">
        <article class="g-card">
          <div class="item-title">Delete “Archive 2026”?</div>
          <div class="card-sub">This permanently removes the workspace and its snapshots.</div>
          <div class="btn-row" style="justify-content:flex-end;margin-top:4px">
            <button type="button" class="g-btn g-btn--ghost g-btn--sm">Cancel</button>
            <button type="button" class="g-btn g-btn--danger g-btn--sm">Delete</button>
          </div>
        </article>

        <div class="g-menu" role="menu">
          <button type="button" class="g-menu-item" role="menuitem">${ICONS.copy}<span>Duplicate</span></button>
          <button type="button" class="g-menu-item" role="menuitem">${ICONS.share}<span>Share Link</span></button>
          <div class="g-menu-div"></div>
          <button type="button" class="g-menu-item g-menu-item--danger" role="menuitem">${ICONS.trash}<span>Delete</span></button>
        </div>
      </div>
    </div>

    <!-- 06 · Header & Breadcrumbs -->
    <div class="kit-section">
      <div class="section-label">06 · Header &amp; Breadcrumbs</div>
      <header class="g-header-bar">
        <div class="item-left" style="gap:10px">
          ${ICONS.search}
          <span class="card-sub">Workspace / Archive / <strong style="color:var(--fg)">v2.4</strong></span>
        </div>
        <div class="btn-row">
          <span class="g-badge mc-tangerine">AL · MK</span>
          <button type="button" class="g-btn g-btn--primary g-btn--sm">Publish</button>
        </div>
      </header>
    </div>

    <!-- 07 · Sidebar Rail & Accordion -->
    <div class="kit-section">
      <div class="section-label">07 · Sidebar Rail &amp; Accordion</div>
      <div class="split-two">
        <aside class="g-sidebar" data-sidebar aria-label="Sidebar">
          <div class="sidebar-label">Workspace</div>
          <button type="button" class="g-side-btn" aria-current="page">
            <span class="item-left" style="gap:8px">${ICONS.inbox}<span>Inbox</span></span>
            <span class="card-sub">12</span>
          </button>
          <button type="button" class="g-side-btn">
            <span class="item-left" style="gap:8px">${ICONS.folder}<span>Projects</span></span>
            <span class="card-sub">4</span>
          </button>
          <button type="button" class="g-side-btn">
            <span class="item-left" style="gap:8px">${ICONS.layers}<span>Releases</span></span>
          </button>
          <button type="button" class="g-side-btn">
            <span class="item-left" style="gap:8px">${ICONS.sliders}<span>Settings</span></span>
          </button>
        </aside>

        <div class="g-accordion" data-accordion>
          <div class="acc-item" data-open="true">
            <button type="button" class="acc-trigger">
              <span>Sandblasted Matte Grain</span>
              ${ICONS.chevron}
            </button>
            <div class="acc-body">
              Fine monochrome grain overlays matte stone and bead-blasted carbon with crisp 5px chamfered corners.
            </div>
          </div>
          <div class="acc-item" data-open="false">
            <button type="button" class="acc-trigger">
              <span>Almost-Sharp Geometry</span>
              ${ICONS.chevron}
            </button>
            <div class="acc-body">
              Precision 5px–6px radii keep edges engineered and calm—never razor-harsh, never bubbly.
            </div>
          </div>
          <div class="acc-item" data-open="false">
            <button type="button" class="acc-trigger">
              <span>1:1 Cross-Pack Parity</span>
              ${ICONS.chevron}
            </button>
            <div class="acc-body">
              Matches every section and element of Packs 01–04 with zero dropped controls.
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 08 · Data Table -->
    <div class="kit-section">
      <div class="section-label">08 · Data Table</div>
      <div class="g-table-wrap">
        <table class="g-table">
          <thead>
            <tr>
              <th>Project</th>
              <th>Status</th>
              <th>Updated</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>Matte Material Kit</td>
              <td><span class="g-badge mc-cobalt">Active</span></td>
              <td class="card-sub">2m ago</td>
              <td>
                <div class="table-actions">
                  <button type="button" class="g-btn g-btn--matte g-btn--sm">Open</button>
                  <button type="button" class="g-btn g-btn--danger g-btn--sm" aria-label="Delete">${ICONS.trash}</button>
                </div>
              </td>
            </tr>
            <tr>
              <td>Core Tokens</td>
              <td><span class="g-badge mc-iris">Synced</span></td>
              <td class="card-sub">1h ago</td>
              <td>
                <div class="table-actions">
                  <button type="button" class="g-btn g-btn--matte g-btn--sm">Open</button>
                  <button type="button" class="g-btn g-btn--danger g-btn--sm" aria-label="Delete">${ICONS.trash}</button>
                </div>
              </td>
            </tr>
            <tr>
              <td>Archive 2025</td>
              <td><span class="g-badge mc-tangerine">Paused</span></td>
              <td class="card-sub">4d ago</td>
              <td>
                <div class="table-actions">
                  <button type="button" class="g-btn g-btn--matte g-btn--sm">Open</button>
                  <button type="button" class="g-btn g-btn--danger g-btn--sm" aria-label="Delete">${ICONS.trash}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 09 · Form Fields -->
    <div class="kit-section">
      <div class="section-label">09 · Form Fields</div>
      <div class="g-form-card">
        <div class="form-row-2">
          <label class="field">
            <span class="field-label">Project Name</span>
            <input class="g-input" type="text" value="Matte Grain" />
          </label>
          <div class="field">
            <span class="field-label">Appearance</span>
            <div class="g-dropdown" data-dropdown data-open="false">
              <button type="button" class="g-dropdown-trigger" aria-haspopup="listbox" aria-expanded="false">
                <span data-dropdown-label>Automatic (System)</span>
                <svg class="g-ico g-dropdown-chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9.5l6 6 6-6"/></svg>
              </button>
              <div class="g-dropdown-menu" role="listbox">
                <button type="button" class="g-dropdown-opt" role="option" aria-selected="true">
                  <span>Automatic (System)</span>
                  <svg class="g-ico g-dropdown-check" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>
                </button>
                <button type="button" class="g-dropdown-opt" role="option" aria-selected="false">
                  <span>Matte Stone</span>
                  <svg class="g-ico g-dropdown-check" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>
                </button>
                <button type="button" class="g-dropdown-opt" role="option" aria-selected="false">
                  <span>Matte Carbon</span>
                  <svg class="g-ico g-dropdown-check" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>
                </button>
              </div>
            </div>
          </div>
        </div>
        <label class="field field--error" data-slug-field>
          <span class="field-label">Custom Domain</span>
          <input class="g-input" type="text" value="invalid domain" data-slug-input />
          <span class="field-error" data-slug-error>Enter a valid hostname without spaces.</span>
        </label>
        <div class="check-row">
          <label class="g-check"><input type="checkbox" checked /><span>Enable surface grain</span></label>
          <label class="g-check"><input type="checkbox" /><span>Reduce motion</span></label>
        </div>
      </div>
    </div>

    <!-- 10 · Toast & Status Banner -->
    <div class="kit-section">
      <div class="section-label">10 · Toast &amp; Status Banner</div>
      <div class="g-toast">
        <span data-toast-msg>Workspace “Archive 2025” deleted</span>
        <button type="button" class="g-toast-btn" data-toast-undo>Undo</button>
      </div>
      <div class="g-banner mc-sky">
        <span>All systems operational · 99.98% uptime</span>
        <span class="g-badge mc-cobalt">LIVE</span>
      </div>
    </div>

    <!-- 11 · Pricing Cards -->
    <div class="kit-section">
      <div class="section-label">11 · Pricing Cards</div>
      <div class="pricing-grid">
        <article class="g-card">
          <div style="display:grid;gap:12px">
            <div class="card-top">
              <span class="card-kicker">Standard</span>
              <span class="g-badge">Free</span>
            </div>
            <div class="card-metric">$0 <span class="card-sub">/ month</span></div>
            <ul class="plan-list">
              <li>${ICONS.check}<span>All 12 matte sections</span></li>
              <li>${ICONS.check}<span>Stone &amp; Carbon tokens</span></li>
            </ul>
          </div>
          <button type="button" class="g-btn g-btn--matte">Get Started</button>
        </article>

        <article class="g-card mc-iris">
          <div style="display:grid;gap:12px">
            <div class="card-top">
              <span class="card-kicker" style="color:inherit;opacity:0.8">Studio Pro</span>
              <span class="g-badge mc-amber">Popular</span>
            </div>
            <div class="card-metric">$24 <span class="card-sub" style="color:inherit;opacity:0.7">/ month</span></div>
            <ul class="plan-list" style="color:inherit;opacity:0.86">
              <li>${ICONS.check}<span>All curated design packs</span></li>
              <li>${ICONS.check}<span>Reusable agent skills</span></li>
            </ul>
          </div>
          <button type="button" class="g-btn g-btn--primary">Upgrade to Pro</button>
        </article>
      </div>
    </div>

    <!-- 12 · Skeleton Loader -->
    <div class="kit-section">
      <div class="section-label">12 · Skeleton Loader</div>
      <article class="g-card">
        <div class="card-top">
          <span class="card-kicker" data-skel-label>Loading Workspace…</span>
          <button type="button" class="g-btn g-btn--matte g-btn--sm" data-skel-toggle>Preview Loaded</button>
        </div>
        <div data-skel-loading style="display:grid;gap:11px">
          <div class="skel-row">
            <div class="skel-bar skel-avatar"></div>
            <div class="skel-lines">
              <div class="skel-bar skel-title"></div>
              <div class="skel-bar skel-sub"></div>
            </div>
          </div>
          <div class="skel-bar skel-block"></div>
          <div class="skel-bar skel-block skel-block--short"></div>
        </div>
        <div data-skel-loaded hidden>
          <div class="card-top">
            <div class="item-left">
              <span class="item-tile">${ICONS.layers}</span>
              <div>
                <div class="item-title">Matte Grain Architectural · Pack 05</div>
                <div class="card-sub">12 component groups · Ready to ship</div>
              </div>
            </div>
            <span class="g-badge">Synced</span>
          </div>
        </div>
      </article>
    </div>
  `;
}

function hydratePane(root) {
  root.innerHTML = buildKitMarkup();

  const navBtns = Array.from(root.querySelectorAll('[data-nav] .g-nav-btn'));
  navBtns.forEach((btn) => {
    btn.addEventListener('click', () => {
      navBtns.forEach((b) => b.removeAttribute('aria-current'));
      btn.setAttribute('aria-current', 'page');
    });
  });

  const segBtns = Array.from(root.querySelectorAll('[data-segment] .g-seg-btn'));
  segBtns.forEach((btn) => {
    btn.addEventListener('click', () => {
      segBtns.forEach((b) => b.setAttribute('aria-pressed', 'false'));
      btn.setAttribute('aria-pressed', 'true');
    });
  });

  root.querySelectorAll('.g-switch').forEach((sw) => {
    sw.addEventListener('click', () => {
      const checked = sw.getAttribute('aria-checked') === 'true';
      sw.setAttribute('aria-checked', String(!checked));
    });
  });

  const slider = root.querySelector('[data-slider]');
  const sliderVal = root.querySelector('[data-slider-val]');
  slider?.addEventListener('input', () => {
    sliderVal.textContent = `${slider.value}%`;
  });

  const sideBtns = Array.from(root.querySelectorAll('[data-sidebar] .g-side-btn'));
  sideBtns.forEach((btn) => {
    btn.addEventListener('click', () => {
      sideBtns.forEach((b) => b.removeAttribute('aria-current'));
      btn.setAttribute('aria-current', 'page');
    });
  });

  root.querySelectorAll('[data-accordion] .acc-trigger').forEach((trigger) => {
    trigger.addEventListener('click', () => {
      const parent = trigger.closest('.acc-item');
      const isOpen = parent.getAttribute('data-open') === 'true';
      parent.setAttribute('data-open', String(!isOpen));
    });
  });

  root.querySelectorAll('[data-dropdown]').forEach((dd) => {
    const trigger = dd.querySelector('.g-dropdown-trigger');
    const label = dd.querySelector('[data-dropdown-label]');
    const opts = Array.from(dd.querySelectorAll('.g-dropdown-opt'));

    const setOpen = (open) => {
      dd.setAttribute('data-open', String(open));
      trigger.setAttribute('aria-expanded', String(open));
    };

    trigger.addEventListener('click', (e) => {
      e.stopPropagation();
      const next = dd.getAttribute('data-open') !== 'true';
      document.querySelectorAll('[data-dropdown]').forEach((other) => {
        if (other !== dd) {
          other.setAttribute('data-open', 'false');
          other.querySelector('.g-dropdown-trigger')?.setAttribute('aria-expanded', 'false');
        }
      });
      setOpen(next);
    });

    opts.forEach((opt) => {
      opt.addEventListener('click', () => {
        opts.forEach((o) => o.setAttribute('aria-selected', 'false'));
        opt.setAttribute('aria-selected', 'true');
        label.textContent = opt.querySelector('span').textContent;
        setOpen(false);
      });
    });
  });

  const slugField = root.querySelector('[data-slug-field]');
  const slugInput = root.querySelector('[data-slug-input]');
  const slugError = root.querySelector('[data-slug-error]');
  slugInput?.addEventListener('input', () => {
    const hasSpace = /\s/.test(slugInput.value);
    slugField.classList.toggle('field--error', hasSpace);
    slugError.style.display = hasSpace ? 'block' : 'none';
  });

  const toastUndo = root.querySelector('[data-toast-undo]');
  const toastMsg = root.querySelector('[data-toast-msg]');
  toastUndo?.addEventListener('click', () => {
    const restored = toastUndo.textContent === 'Restored';
    toastUndo.textContent = restored ? 'Undo' : 'Restored';
    toastMsg.textContent = restored
      ? 'Workspace “Archive 2025” deleted'
      : 'Workspace “Archive 2025” restored';
  });

  const skelToggle = root.querySelector('[data-skel-toggle]');
  const skelLoading = root.querySelector('[data-skel-loading]');
  const skelLoaded = root.querySelector('[data-skel-loaded]');
  const skelLabel = root.querySelector('[data-skel-label]');
  skelToggle?.addEventListener('click', () => {
    const showingLoaded = !skelLoaded.hidden;
    skelLoaded.hidden = showingLoaded;
    skelLoading.style.display = showingLoaded ? 'grid' : 'none';
    skelToggle.textContent = showingLoaded ? 'Preview Loaded' : 'Show Skeleton';
    skelLabel.textContent = showingLoaded ? 'Loading Workspace…' : 'Workspace Ready';
  });
}

hydratePane(document.getElementById('kit-light'));
hydratePane(document.getElementById('kit-dark'));

document.addEventListener('click', () => {
  document.querySelectorAll('[data-dropdown][data-open="true"]').forEach((dd) => {
    dd.setAttribute('data-open', 'false');
    dd.querySelector('.g-dropdown-trigger')?.setAttribute('aria-expanded', 'false');
  });
});

document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    document.querySelectorAll('[data-dropdown][data-open="true"]').forEach((dd) => {
      dd.setAttribute('data-open', 'false');
      dd.querySelector('.g-dropdown-trigger')?.setAttribute('aria-expanded', 'false');
    });
  }
});
