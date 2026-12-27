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

document.addEventListener("keydown", event => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey) && event.target.matches("textarea:not([readonly])")) {
    event.preventDefault()
    event.target.form.requestSubmit(document.querySelector("[value=check]"))
  }
})

document.addEventListener("submit", async event => {
  if (event.target.matches(".delete-attempt")) {
    if (!confirm("Permanently delete this attempt from history?")) event.preventDefault()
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
  try {
    const response = await fetch("/practice", {
      method: "POST", body: data, headers: {"X-Partial": "true"}
    })
    if (!response.ok) throw new Error()
    const html = await response.text()
    if (feedback) {
      document.querySelector("textarea").readOnly = true
      document.querySelector("#feedback").innerHTML = html
    } else {
      section.outerHTML = html
    }
  } catch {
    alert("Could not update practice. Reload to check your saved attempt.")
  } finally {
    section.inert = false
  }
  document.querySelector("textarea:not([readonly]), .primary").focus()
})
