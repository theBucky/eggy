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

  find(role, text, root = this.scope()) {
    const roles = {
      alert: '[role=alert]',
      button: 'button',
      heading: 'h1, h2, [role=heading]',
      text: '*'
    }

    for (const element of this.elements(root)) {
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

  click(role, text, root) {
    const element = this.find(role, text, root)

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

  navigate(role, text) {
    return this.click(role, text, document.body)
  }
}
