<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}} | Varoom</title>

  <!-- Fonts and styles only: this site uses no JavaScript. -->
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Mulish:wght@700;800&display=swap">
  <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
  <header class="site-header">
    <div class="site-header__inner max-container">
      <a class="site-header__logo" href="/" aria-label="Varoom home">
        <img src="/static/img/varoom-logo.svg" alt="Varoom" width="322" height="83">
      </a>

      <nav class="site-nav" aria-label="Main">
        <a class="site-nav__link" href="/">Tours &amp; Activities
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
        </a>
        <a class="site-nav__link" href="/">Places To Stay
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
        </a>
        <a class="site-nav__link" href="/">Destinations
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
        </a>
        <a class="btn-search-activities" href="/">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
          <span>Search Activities</span>
        </a>
        <a class="btn-menu" href="/" aria-label="More">
          <img src="/static/img/menu.svg" alt="" width="50" height="50">
        </a>
      </nav>
    </div>
  </header>

  <main class="site-main">
    <div class="max-container">
      {{.LayoutContent}}
    </div>
  </main>
</body>
</html>