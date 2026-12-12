import { Controller } from "@hotwired/stimulus"

export default class extends Controller {
  static targets = ["code", "gutter", "output", "about"]

  // Format replaces the whole textarea, so redraw the line numbers on every connect
  codeTargetConnected() {
    this.refreshGutter()
  }

  keydown(event) {
    if (event.key === "Enter" && event.shiftKey) {
      event.preventDefault()
      this.element.requestSubmit()
      return
    }
    if (event.key === "Tab" && !event.metaKey && !event.ctrlKey && !event.altKey) {
      event.preventDefault()
      // execCommand is deprecated, but it is the only way to insert text without breaking the textarea's undo history
      document.execCommand("insertText", false, "\t")
    }
  }

  refreshGutter() {
    const lines = this.codeTarget.value.split("\n").length
    this.gutterTarget.textContent = Array.from({ length: lines }, (_, i) => i + 1).join("\n")
    // Size the editor to the number of code lines and give the rest to the output pane; CSS max-height caps it
    this.codeTarget.style.height = "auto"
    this.codeTarget.style.height = `${this.codeTarget.scrollHeight}px`
    this.syncScroll()
  }

  syncScroll() {
    this.gutterTarget.scrollTop = this.codeTarget.scrollTop
  }

  toggleAbout() {
    this.aboutTarget.hidden = !this.aboutTarget.hidden
  }

  waiting(event) {
    this.aboutTarget.hidden = true
    if (event.detail.formSubmission.submitter?.formAction.endsWith("/run")) {
      this.outputTarget.innerHTML = '<pre class="output-body"><span class="system">Waiting for remote server...</span></pre>'
    }
  }
}
