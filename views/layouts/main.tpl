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
  {{template "partials/header.tpl" .}}

  <main class="site-main">
    <div class="max-container">
      {{.LayoutContent}}
    </div>
  </main>
</body>
</html>