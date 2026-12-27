const themeButton = document.querySelector(".theme")

function setTheme(theme) {
  document.documentElement.dataset.theme = theme
  themeButton.title = theme === "dark" ? "Switch to light mode" : "Switch to dark mode"
  themeButton.setAttribute("aria-label", themeButton.title)
}

try {
  setTheme(localStorage.getItem("theme") === "light" ? "light" : "dark")
} catch {
  setTheme("dark")
}

themeButton.addEventListener("click", () => {
  const theme = document.documentElement.dataset.theme === "dark" ? "light" : "dark"
  setTheme(theme)
  try {
    localStorage.setItem("theme", theme)
  } catch {
    // The switch still works when browser storage is disabled.
  }
})

if (/Mac|iPhone|iPad/.test(navigator.platform)) {
  for (const modifier of document.querySelectorAll(".shortcuts span")) {
    modifier.textContent = "⌘"
  }
}

document.addEventListener("keydown", event => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey) && !event.altKey &&
      !event.isComposing) {
    const form = document.getElementById("translation")
    const action = event.shiftKey ? "skip" : "check"
    const button = form?.querySelector(`button[value="${action}"]`)
    if (!button) return
    event.preventDefault()
    if (!event.repeat) form.requestSubmit(button)
  }
})

const deletion = document.querySelector(".delete-attempt")
if (deletion) {
  const button = deletion.querySelector("button")
  const filters = deletion.querySelector(".filters")
  const [language, verdict] = filters.querySelectorAll("select")
  const entries = deletion.querySelectorAll(".entry")
  const empty = deletion.querySelector("[role=status]")

  function updateSelection() {
    const count = deletion.querySelectorAll("input:checked").length
    button.hidden = count === 0
    button.textContent = `Delete selected (${count})`
  }

  function filterHistory() {
    for (const entry of entries) {
      entry.hidden = Boolean(
        (language.value && entry.dataset.language !== language.value) ||
        (verdict.value && entry.dataset.verdict !== verdict.value)
      )
      if (entry.hidden) entry.querySelector("input").checked = false
    }
    empty.hidden = Boolean(deletion.querySelector(".entry:not([hidden])"))
    updateSelection()
  }

  filters.hidden = false
  filters.addEventListener("change", filterHistory)
  deletion.addEventListener("change", updateSelection)
  window.addEventListener("pageshow", filterHistory)
  filterHistory()
}

const practiceStatus = document.querySelector("#practice-status")
const generating = "Generating exercise…"

document.addEventListener("input", event => {
  if (event.target.name === "practiceRequest") {
    const value = event.target.value.trim()
    document.querySelector("#practice").toggleAttribute("data-custom", Boolean(value))
  }
})

window.addEventListener("pageshow", event => {
  if (event.persisted && practiceStatus) practiceStatus.textContent = ""
})

document.addEventListener("submit", async event => {
  if (event.target.matches(".delete-attempt")) {
    const count = event.target.querySelectorAll("input:checked").length
    const attempts = count === 1 ? "this attempt" : `${count} attempts`
    if (!count || !confirm(`Permanently delete ${attempts} from history?`)) event.preventDefault()
    return
  }
  if (!event.target.closest("#practice")) return
  event.preventDefault()
  const button = event.submitter
  const data = new URLSearchParams(new FormData(event.target, button))
  const feedback = ["check", "recheck"].includes(button.value)
  const section = document.querySelector("#practice")
  if (section.inert) return
  section.inert = true
  if (feedback) {
    practiceStatus.textContent = "Checking translation…"
  } else if (button.name === "language") {
    practiceStatus.textContent = "Switching language…"
  } else if (button.value !== "retry") {
    practiceStatus.textContent = generating
  }
  try {
    const response = await fetch("/practice", {
      method: "POST", body: data, headers: {"X-Partial": "true"}
    })
    if (!response.ok) throw new Error()
    const html = await response.text()
    if (feedback) {
      document.querySelector("textarea").readOnly = true
      const update = new DOMParser().parseFromString(html, "text/html")
      section.querySelector(".count").innerHTML = update.querySelector(".count").innerHTML
      document.querySelector("#feedback").innerHTML = update.querySelector("#feedback").innerHTML
    } else {
      section.outerHTML = html
    }
  } catch {
    alert("Could not update practice. Reload to check your saved attempt.")
  } finally {
    practiceStatus.textContent = ""
    section.inert = false
  }
  document.querySelector("textarea:not([readonly]), .primary")?.focus()
})
