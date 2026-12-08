<section class="search-band">
  <h1 class="search-band__title">{{.ErrorTitle}}</h1>
  <p class="search-band__text">{{.ErrorMessage}}</p>

  {{template "partials/search-form.tpl" .}}

  <a class="search-band__link" href="/">Back to home</a>
</section>