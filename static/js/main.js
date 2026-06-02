document.addEventListener('DOMContentLoaded', function () {
  var currentPath = window.location.pathname
  var navLinks = document.querySelectorAll('.sidebar .nav-link')
  navLinks.forEach(function (link) {
    if (link.getAttribute('href') === currentPath) {
      link.classList.add('active')
    }
  })

  var forms = document.querySelectorAll('form')
  forms.forEach(function (form) {
    form.addEventListener('submit', function (e) {
      var requiredFields = form.querySelectorAll('[required]')
      var valid = true
      requiredFields.forEach(function (field) {
        if (!field.value.trim()) {
          field.classList.add('is-invalid')
          valid = false
        } else {
          field.classList.remove('is-invalid')
        }
      })
      if (!valid) {
        e.preventDefault()
      }
    })
  })

  var alerts = document.querySelectorAll('.alert')
  alerts.forEach(function (alert) {
    setTimeout(function () {
      alert.style.transition = 'opacity 0.5s'
      alert.style.opacity = '0'
      setTimeout(function () {
        alert.remove()
      }, 500)
    }, 5000)
  })
})
