(function () {
  var qInput = document.getElementById('q-input');
  var searchForm = document.getElementById('header-search-form');
  var catInput = document.getElementById('cat-input');
  var marketInput = document.getElementById('market-input');
  var areaInput = document.getElementById('area-input');
  var selectedInput = document.getElementById('selected-input');
  var limitInput = document.getElementById('limit-input');
  var results = document.getElementById('results-region');
  var summary = document.getElementById('results-summary');
  var marketLabel = document.getElementById('active-market-label');
  var catSelect = document.getElementById('cat-select');
  var marketSelect = document.getElementById('market-select');
  var detailPane = document.getElementById('detail-pane');
  var detailBody = document.getElementById('detail-panel-body');
  var detailFullLink = document.getElementById('detail-full-link');
  var drawerClose = document.getElementById('drawer-close');
  var drawerBackdrop = document.getElementById('drawer-backdrop');

  var SCROLL_KEY = 'jdex-catalog-scroll';
  var LAST_URL_KEY = 'jdex-catalog-url';

  // Wire map shop-selector buttons anywhere on page (detail panel or /parts/{slug})
  function bindMapTabs(root) {
    (root || document).querySelectorAll('.map-tab-btn[data-map-src]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var section = btn.closest('.dp-map-section, .pd-map-section');
        if (!section) return;
        var frame = section.querySelector('.map-frame');
        if (!frame) return;
        frame.src = btn.getAttribute('data-map-src') || '';
        frame.title = btn.getAttribute('data-map-title') || 'Shop location map';
        section.querySelectorAll('.map-tab-btn').forEach(function (b) {
          b.classList.toggle('is-active', b === btn);
        });
      });
    });
  }
  bindMapTabs(document);

  // Back button on /parts/{slug} restores catalog URL (filters) and scroll position
  document.querySelectorAll('.js-back-to-catalog').forEach(function (link) {
    link.addEventListener('click', function (e) {
      try {
        var savedUrl = sessionStorage.getItem(LAST_URL_KEY);
        if (savedUrl && document.referrer && document.referrer.indexOf(window.location.origin) === 0 && window.history.length > 1) {
          e.preventDefault();
          window.history.back();
        } else if (savedUrl) {
          link.setAttribute('href', savedUrl);
        }
      } catch (_) {}
    });
  });

  // If we are not on the home catalog page, stop here.
  if (!results || !catInput || !marketInput || !areaInput) {
    return;
  }

  // Restore scroll position when returning via browser Back
  try {
    var navEntries = performance.getEntriesByType && performance.getEntriesByType('navigation');
    var isBack = navEntries && navEntries[0] && navEntries[0].type === 'back_forward';
    if (isBack) {
      var savedY = parseInt(sessionStorage.getItem(SCROLL_KEY) || '0', 10);
      if (savedY > 0) {
        setTimeout(function () { window.scrollTo(0, savedY); }, 30);
      }
    }
  } catch (_) {}

  function saveCatalogState() {
    try {
      sessionStorage.setItem(LAST_URL_KEY, window.location.pathname + window.location.search);
      sessionStorage.setItem(SCROLL_KEY, String(window.scrollY || 0));
    } catch (_) {}
  }

  function isTabletDrawer() {
    return window.innerWidth >= 700 && window.innerWidth <= 1099;
  }

  function isMobile() {
    return window.innerWidth < 700;
  }

  function openDrawer() {
    if (!detailPane || !isTabletDrawer()) return;
    detailPane.classList.add('is-open');
    if (drawerBackdrop) drawerBackdrop.hidden = false;
    if (drawerClose) drawerClose.focus();
  }

  function closeDrawer() {
    if (!detailPane) return;
    detailPane.classList.remove('is-open');
    if (drawerBackdrop) drawerBackdrop.hidden = true;
  }

  if (drawerClose) drawerClose.addEventListener('click', closeDrawer);
  if (drawerBackdrop) drawerBackdrop.addEventListener('click', closeDrawer);
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && detailPane && detailPane.classList.contains('is-open')) {
      closeDrawer();
    }
  });

  function currentParams() {
    var params = new URLSearchParams();
    var q = qInput ? qInput.value.trim() : '';
    if (q) params.set('q', q);
    if (catInput.value) params.set('category', catInput.value);
    if (marketInput.value) params.set('market', marketInput.value);
    if (areaInput.value) params.set('area', areaInput.value);
    if (selectedInput && selectedInput.value) params.set('selected', selectedInput.value);
    var lim = parseInt(limitInput ? limitInput.value : '50', 10);
    if (lim > 50) params.set('limit', String(lim));
    return params;
  }

  function syncURL() {
    var qs = currentParams().toString();
    var nextUrl = qs ? '/?' + qs : '/';
    window.history.replaceState(null, '', nextUrl);
    saveCatalogState();
  }

  function syncFilterControls() {
    var cat = catInput.value;
    var market = marketInput.value;
    var area = areaInput.value;

    document.querySelectorAll('.market-tab[data-area]').forEach(function (a) {
      var active = (a.getAttribute('data-area') || '') === area;
      a.classList.toggle('is-active', active);
      a.setAttribute('aria-selected', active ? 'true' : 'false');
      if (active && marketLabel) {
        marketLabel.textContent = area ? ('Market: ' + a.textContent.trim()) : 'Market: All Karachi markets';
      }
    });

    document.querySelectorAll('.switch-btn[data-market]').forEach(function (b) {
      var active = (b.getAttribute('data-market') || '') === market;
      b.classList.toggle('is-active', active);
      b.setAttribute('aria-pressed', active ? 'true' : 'false');
    });

    document.querySelectorAll('.cat-item[data-category]').forEach(function (a) {
      a.classList.toggle('is-active', (a.getAttribute('data-category') || '') === cat);
    });

    if (catSelect && catSelect.value !== cat) catSelect.value = cat;
    if (marketSelect && marketSelect.value !== market) marketSelect.value = market;
  }

  function updateSummaryFromDOM() {
    if (!summary) return;
    var meta = results.querySelector('.results-meta-data');
    if (!meta) return;
    var total = meta.getAttribute('data-total') || '0';
    var loaded = meta.getAttribute('data-loaded') || '0';
    var query = meta.getAttribute('data-query') || '';
    var hasFilters = meta.getAttribute('data-has-filters') === '1';

    summary.textContent = '';
    summary.appendChild(document.createTextNode('Showing '));
    var s1 = document.createElement('span');
    s1.className = 'tnum';
    s1.textContent = loaded;
    summary.appendChild(s1);
    summary.appendChild(document.createTextNode(' of '));
    var s2 = document.createElement('span');
    s2.className = 'tnum';
    s2.textContent = total;
    summary.appendChild(s2);
    if (query) {
      summary.appendChild(document.createTextNode(' matching \u201c' + query + '\u201d'));
    }
    if (hasFilters) {
      summary.appendChild(document.createTextNode(' \u00b7 '));
      var clr = document.createElement('a');
      clr.href = '/';
      clr.className = 'inline-link js-clear-filters';
      clr.textContent = 'Clear filters';
      summary.appendChild(clr);
    }
  }

  var detailAbort = null;
  function loadPartDetail(slug, shouldOpenDrawer) {
    if (!slug || !detailBody || isMobile()) return;
    if (selectedInput) selectedInput.value = slug;
    document.querySelectorAll('.part-row').forEach(function (r) {
      r.classList.toggle('is-selected', r.getAttribute('data-slug') === slug);
    });
    if (detailFullLink) {
      detailFullLink.href = '/parts/' + encodeURIComponent(slug);
      detailFullLink.hidden = false;
    }
    syncURL();

    if (detailAbort) detailAbort.abort();
    detailAbort = new AbortController();

    fetch('/partials/part-detail/' + encodeURIComponent(slug), { signal: detailAbort.signal })
      .then(function (r) { return r.ok ? r.text() : Promise.reject(r.status); })
      .then(function (html) {
        detailBody.innerHTML = html;
        detailBody.scrollTop = 0;
        bindMapTabs(detailBody);
        if (shouldOpenDrawer) openDrawer();
      })
      .catch(function () {});
  }

  var listAbort = null;
  var searchTimer = null;

  function fetchResults(resetLimit) {
    if (resetLimit && limitInput) {
      limitInput.value = '50';
    }
    syncFilterControls();
    syncURL();

    if (listAbort) listAbort.abort();
    listAbort = new AbortController();

    var qs = currentParams().toString();
    fetch('/partials/parts' + (qs ? '?' + qs : ''), { signal: listAbort.signal })
      .then(function (r) { return r.ok ? r.text() : Promise.reject(r.status); })
      .then(function (html) {
        results.innerHTML = html;
        updateSummaryFromDOM();
        // If current selection isn't visible in new results on desktop, load the first result.
        if (!isMobile() && !isTabletDrawer()) {
          var sel = selectedInput ? selectedInput.value : '';
          var stillPresent = sel && results.querySelector('.part-row[data-slug="' + sel.replace(/"/g, '') + '"]');
          if (!stillPresent) {
            var firstRow = results.querySelector('.part-row[data-slug]');
            if (firstRow) {
              loadPartDetail(firstRow.getAttribute('data-slug'), false);
            } else if (detailBody) {
              if (selectedInput) selectedInput.value = '';
              if (detailFullLink) detailFullLink.hidden = true;
              detailBody.innerHTML = '<p class="detail-empty">No part selected.</p>';
              syncURL();
            }
          }
        }
      })
      .catch(function () {});
  }

  function clearAllFilters() {
    if (qInput) qInput.value = '';
    catInput.value = '';
    marketInput.value = '';
    areaInput.value = '';
    if (limitInput) limitInput.value = '50';
    fetchResults(true);
  }

  // Search input (debounced)
  if (qInput) {
    qInput.addEventListener('input', function () {
      clearTimeout(searchTimer);
      searchTimer = setTimeout(function () { fetchResults(true); }, 150);
    });
  }
  if (searchForm) {
    searchForm.addEventListener('submit', function (e) {
      e.preventDefault();
      clearTimeout(searchTimer);
      fetchResults(true);
    });
  }

  // Market tabs
  document.querySelectorAll('.market-tab[data-area]').forEach(function (a) {
    a.addEventListener('click', function (e) {
      e.preventDefault();
      var nextArea = a.getAttribute('data-area') || '';
      areaInput.value = nextArea;
      // Physical market tabs shouldn't conflict with an active "online" seller switch.
      if (nextArea && marketInput.value === 'online') {
        marketInput.value = '';
      }
      fetchResults(true);
    });
  });

  // Desktop seller switch
  document.querySelectorAll('.switch-btn[data-market]').forEach(function (b) {
    b.addEventListener('click', function () {
      var nextMarket = b.getAttribute('data-market') || '';
      marketInput.value = nextMarket;
      if (nextMarket === 'online') {
        areaInput.value = '';
      }
      fetchResults(true);
    });
  });

  // Desktop category list
  document.querySelectorAll('.cat-item[data-category]').forEach(function (a) {
    a.addEventListener('click', function (e) {
      e.preventDefault();
      catInput.value = a.getAttribute('data-category') || '';
      fetchResults(true);
    });
  });

  // Tablet / mobile dropdowns
  if (catSelect) {
    catSelect.addEventListener('change', function () {
      catInput.value = catSelect.value;
      fetchResults(true);
    });
  }
  if (marketSelect) {
    marketSelect.addEventListener('change', function () {
      marketInput.value = marketSelect.value;
      if (marketSelect.value === 'online') {
        areaInput.value = '';
      }
      fetchResults(true);
    });
  }

  // Delegated clicks inside results (row select, load more, clear filters, mobile links)
  document.addEventListener('click', function (e) {
    var clearBtn = e.target.closest('.js-clear-filters');
    if (clearBtn) {
      e.preventDefault();
      clearAllFilters();
      return;
    }

    var loadMoreBtn = e.target.closest('.js-load-more');
    if (loadMoreBtn) {
      var nextLim = loadMoreBtn.getAttribute('data-next-limit') || '100';
      if (limitInput) limitInput.value = nextLim;
      loadMoreBtn.disabled = true;
      loadMoreBtn.textContent = 'Loading...';
      fetchResults(false);
      return;
    }

    var mobileLink = e.target.closest('.mobile-part-link');
    if (mobileLink) {
      saveCatalogState();
      return;
    }

    var partRow = e.target.closest('.part-row[data-slug]');
    if (partRow && !isMobile()) {
      // Allow ctrl/cmd/middle-click to open full URL in new tab
      if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button === 1) return;
      e.preventDefault();
      loadPartDetail(partRow.getAttribute('data-slug'), true);
    }
  });

  // Keyboard selection on table rows
  document.addEventListener('keydown', function (e) {
    var row = e.target.closest && e.target.closest('.part-row[data-slug]');
    if (!row || isMobile()) return;
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      loadPartDetail(row.getAttribute('data-slug'), true);
    } else if (e.key === 'ArrowDown' && row.nextElementSibling && row.nextElementSibling.classList.contains('part-row')) {
      e.preventDefault();
      row.nextElementSibling.focus();
    } else if (e.key === 'ArrowUp' && row.previousElementSibling && row.previousElementSibling.classList.contains('part-row')) {
      e.preventDefault();
      row.previousElementSibling.focus();
    }
  });

  // Save scroll before leaving via full page link
  window.addEventListener('pagehide', saveCatalogState);
})();
