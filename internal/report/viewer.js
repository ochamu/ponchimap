(() => {
  const byId = id => document.getElementById(id)
  const viewport = byId('viewport')
  const sheet = byId('sheet')
  const pages = byId('pages')
  const home = byId('home')
  const search = byId('search')
  const diagram = byId('overlay').viewBox.baseVal
  let current = home
  let homeScroll = 0
  let active = []
  let zoom = 1

  function resize(factor = 1) {
    const style = getComputedStyle(viewport)
    const w = viewport.offsetWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
    const h = viewport.offsetHeight - parseFloat(style.paddingTop) - parseFloat(style.paddingBottom)
    const fit = Math.min(w / diagram.width, h / diagram.height, 1)
    const previous = zoom
    zoom = Math.max(fit, Math.min(3, factor === 1 ? fit : zoom * factor))
    const frame = viewport.getBoundingClientRect()
    const before = sheet.getBoundingClientRect()
    const cx = frame.left + viewport.clientWidth / 2
    const cy = frame.top + viewport.clientHeight / 2
    sheet.style.width = diagram.width * zoom + 'px'
    const after = sheet.getBoundingClientRect()
    if (active.length && factor !== 1) active[0].scrollIntoView({ block: 'center', inline: 'center' })
    else viewport.scrollBy(after.left + (cx - before.left) * zoom / previous - cx,
                           after.top + (cy - before.top) * zoom / previous - cy)
    byId('scale').textContent = Math.round(zoom * 100) + '%'
    byId('out').disabled = zoom <= fit
    byId('in').disabled = zoom >= 3
  }
  byId('in').onclick = () => resize(1.4)
  byId('out').onclick = () => resize(1 / 1.4)
  byId('fit').onclick = () => resize()
  // Scrollbars change the content box when zooming. Observing it would
  // immediately fit the diagram again on systems with non-overlay scrollbars.
  new ResizeObserver(() => resize()).observe(viewport, { box: 'border-box' })

  function highlight(panel, target) {
    for (const area of active) area.classList.remove('active')
    for (const area of document.querySelectorAll('#overlay .preview')) area.classList.remove('preview')
    const ids = new Set()
    if (panel.dataset.at) ids.add(panel.dataset.at)
    if (panel.id === 's_mismatches' || panel.id === 's_unconfirmed') {
      for (const link of (target || panel).querySelectorAll('a[href^="#r_"]')) {
        const id = byId(link.hash.slice(1))?.dataset.at
        if (id) ids.add(id)
      }
    }
    active = [...ids].map(id => byId('area_' + id)).filter(Boolean)
    for (const area of active) area.classList.add('active')
    active[0]?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  }

  function show(initial = false) {
    const target = byId(location.hash.slice(1))
    const panel = target?.closest('.panel') || home
    if (current === home) homeScroll = pages.scrollTop
    current.classList.remove('current')
    panel.classList.add('current')
    current = panel
    for (const link of document.querySelectorAll('nav a')) {
      if (link.hash === '#' + panel.id) link.setAttribute('aria-current', 'page')
      else link.removeAttribute('aria-current')
    }
    highlight(panel, target)
    pages.scrollTop = panel === home ? homeScroll : 0
    if (target && target !== panel && panel.contains(target)) target.scrollIntoView({ block: 'start' })
    if (!initial) (panel.contains(target) ? target : panel).focus({ preventScroll: true })
  }
  window.addEventListener('hashchange', () => show())
  document.addEventListener('keydown', event => {
    if (event.key === 'Escape' && current !== home) location.hash = 'home'
  })

  const lists = [...home.querySelectorAll('.catalog')]
  const normalize = value => value.normalize('NFKC').toLowerCase()
  const items = [...home.querySelectorAll('.list a')].map(link => {
    const target = byId(link.hash.slice(1))
    return { link, text: normalize(link.textContent + ' ' + target.textContent) }
  })
  function filter() {
    const terms = normalize(search.value).trim().split(/\s+/)
    let count = 0
    for (const { link, text } of items) {
      link.parentElement.hidden = !terms.every(term => text.includes(term))
      if (!link.parentElement.hidden) count++
    }
    for (const list of lists) {
      const n = list.querySelectorAll('li:not([hidden])').length
      list.hidden = n === 0
      list.querySelector('small').textContent = n
    }
    byId('results').textContent = !terms[0] ? '' : count ? count + ' 件が一致' : '該当する項目がありません'
  }
  search.addEventListener('input', filter)
  for (const link of document.querySelectorAll('.list a[data-at]')) {
    const area = byId('area_' + link.dataset.at)
    if (!area) continue
    for (const event of ['mouseenter', 'focus']) link.addEventListener(event, () => area.classList.add('preview'))
    for (const event of ['mouseleave', 'blur']) link.addEventListener(event, () => area.classList.remove('preview'))
  }
  filter()
  document.body.classList.add('ready')
  resize()
  show(true)
})()
