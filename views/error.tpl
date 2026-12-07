<section class="search-band">
  <h1 class="search-band__title">{{.ErrorTitle}}</h1>
  <p class="search-band__text">{{.ErrorMessage}}</p>

  <form class="search-pill" action="/search" method="get" role="search">
    <label class="visually-hidden" for="location">Where Are You Traveling To?</label>
    <input class="search-pill__input" id="location" type="text" name="location" value="{{.Location}}"
           placeholder="Where Are You Traveling To?"
           maxlength="100" autocomplete="off" required>
    <button class="search-pill__button" type="submit">Search</button>
  </form>

  <a class="search-band__link" href="/">Back to home</a>
</section>