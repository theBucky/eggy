const AXES = {
  x: {
    pointer: 'clientX',
    edge: 'left',
    border: 'clientLeft',
    seen: 'clientWidth',
    whole: 'scrollWidth',
    length: 'offsetWidth',
    position: 'scrollLeft',
    end: 'calc(100cqw - 100%) 0'
  },
  y: {
    pointer: 'clientY',
    edge: 'top',
    border: 'clientTop',
    seen: 'clientHeight',
    whole: 'scrollHeight',
    length: 'offsetHeight',
    position: 'scrollTop',
    end: '0 calc(100cqh - 100%)'
  }
} as const

let anchors = 0

function anchorOf(element: HTMLElement): string {
  element.style.anchorName ||= `--scroller-${++anchors}`

  return element.style.anchorName
}

function div(className: string): HTMLElement {
  const element = document.createElement('div')

  element.className = className

  return element
}

// The scrollbar sits next to `port`, the box the scroller is seen through, so that neither the
// port's layout nor its fade reaches it.
function mountScrollbar(
  axis: keyof typeof AXES,
  scroller: HTMLElement,
  port: HTMLElement
): { bar: HTMLElement; unmount: () => void } {
  const { pointer, edge, border, seen, whole, length, position, end } = AXES[axis]
  const frame = div('scrollbar-frame')
  const bar = div('scrollbar')
  const thumb = div('scrollbar-thumb')

  scroller.style.scrollbarWidth = 'none'
  frame.ariaHidden = 'true'
  frame.dataset.axis = axis
  frame.style.setProperty('--port', anchorOf(port))
  frame.style.setProperty('--scroller', anchorOf(scroller))
  bar.append(thumb)
  frame.append(bar)
  port.after(frame)

  thumb.animate(
    { translate: ['0 0', end] },
    { timeline: new ScrollTimeline({ source: scroller, axis }), fill: 'both' }
  )

  const resized = new ResizeObserver(() => {
    bar.hidden = scroller[seen] >= scroller[whole]
    thumb.style.setProperty('--share', String(scroller[seen] / scroller[whole]))
  })

  function observe(): void {
    resized.disconnect()

    for (const element of [scroller, ...scroller.children]) {
      resized.observe(element)
    }
  }

  const changed = new MutationObserver(observe)

  changed.observe(scroller, { childList: true })
  observe()

  const fade = new Animation(
    new KeyframeEffect(
      bar,
      { opacity: [1, 1, 0], visibility: ['visible', 'visible', 'hidden'], offset: [0, 0.7, 1] },
      1000
    )
  )

  scroller.addEventListener('scroll', () => {
    fade.currentTime = 0
    fade.play()
  })

  // How far into the thumb the pointer holds on.
  let grip = 0

  function drag(event: PointerEvent): void {
    const travelled = event[pointer] - grip - bar.getBoundingClientRect()[edge] - bar[border]

    scroller[position] =
      (travelled / (bar[seen] - thumb[length])) * (scroller[whole] - scroller[seen])
  }

  bar.addEventListener('pointerdown', (event) => {
    if (event.button !== 0) {
      return
    }

    grip =
      event.target === thumb
        ? event[pointer] - thumb.getBoundingClientRect()[edge]
        : thumb[length] / 2
    bar.setPointerCapture(event.pointerId)
    drag(event)
  })
  bar.addEventListener('pointermove', (event) => {
    if (bar.hasPointerCapture(event.pointerId)) {
      drag(event)
    }
  })
  // Keeps the focus and the text selection.
  bar.addEventListener('mousedown', (event) => event.preventDefault())
  bar.addEventListener('wheel', (event) => {
    event.preventDefault()
    scroller.scrollBy(event.deltaX, 0)
    port.scrollBy(0, event.deltaY)
  })

  return {
    bar,
    unmount: () => {
      resized.disconnect()
      changed.disconnect()
      frame.remove()
    }
  }
}

export function verticalScrollbar(scroller: HTMLElement): () => void {
  return mountScrollbar('y', scroller, scroller).unmount
}

export function horizontalScrollbar(scroller: HTMLElement): () => void {
  const timeline = new ViewTimeline({ subject: scroller })
  let port = scroller.parentElement

  while (port !== null && port !== timeline.source) {
    port = port.parentElement
  }

  if (port === null) {
    throw new TypeError('A horizontal scrollbar needs a scroll container around its scroller')
  }

  const { bar, unmount } = mountScrollbar('x', scroller, port)
  const lane = bar.offsetHeight

  // Rises into view along with the scroller's first line, then waits right below the port for the
  // scroller's own bottom edge and follows that edge out.
  bar.animate(
    { transform: ['translateY(100%)', 'none'] },
    {
      timeline,
      fill: 'both',
      rangeStart: 'entry-crossing 0%',
      rangeEnd: `entry-crossing ${lane}px`
    }
  )
  bar.animate(
    { translate: ['0 0', '0 -100cqh'] },
    {
      timeline,
      fill: 'both',
      rangeStart: 'entry-crossing 100%',
      rangeEnd: `exit-crossing calc(100% + ${lane}px)`
    }
  )

  return unmount
}
