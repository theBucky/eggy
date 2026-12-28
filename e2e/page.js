globalThis.page = {
  // An open dialog hides the rest of the page from the user.
  scope() {
    return document.querySelector('[role=alertdialog]') ?? document.querySelector('main')
  },

  *elements(root) {
    for (const element of root.querySelectorAll('*')) {
      yield element

      if (element.shadowRoot) {
        yield* this.elements(element.shadowRoot)
      }
    }
  },

  // Finds the element of the role around a visible element that holds exactly the text.
  find(role, text) {
    const roles = {
      alert: '[role=alert]',
      button: 'button',
      heading: 'h1, h2, [role=heading]',
      text: '*'
    }

    for (const element of this.elements(this.scope())) {
      if (
        element.textContent.trim() === text &&
        element.checkVisibility({ opacityProperty: true, visibilityProperty: true })
      ) {
        const found = element.closest(roles[role])

        if (found) {
          return found
        }
      }
    }
  },

  // Reports whether the element could be clicked, which takes one that nothing covers.
  click(role, text) {
    const element = this.find(role, text)

    if (!element || element.disabled) {
      return false
    }

    const { x, y, width, height } = element.getBoundingClientRect()
    const target = document.elementFromPoint(x + width / 2, y + height / 2)

    if (!element.contains(target)) {
      return false
    }

    target.click()

    return true
  },

  frame() {
    return new Promise(requestAnimationFrame)
  },

  // Scrolls the code of the release notes, which shows its scrollbar, and presses the track away from
  // the middle of the thumb. Automation sends no pointer input to pages, and WebKit lets no event of
  // the page's own capture the pointer, which leaves dragging out of reach.
  async pressTrack(distance) {
    const code = document.querySelector('main pre')
    const bar = document.querySelector('[data-axis="x"] > .scrollbar')
    const thumb = bar.firstElementChild

    code.scrollLeft = 200
    await this.frame()
    await this.frame()

    const from = thumb.getBoundingClientRect()
    const gap =
      bar.getBoundingClientRect().top -
      code.closest('.overflow-y-auto').getBoundingClientRect().bottom
    const clientX = from.x + from.width / 2 + distance
    const clientY = from.y + from.height / 2

    document
      .elementFromPoint(clientX, clientY)
      .dispatchEvent(
        new PointerEvent('pointerdown', { bubbles: true, pointerId: 1, clientX, clientY })
      )
    await this.frame()
    await this.frame()

    return { gap, moved: thumb.getBoundingClientRect().x - from.x }
  }
}
