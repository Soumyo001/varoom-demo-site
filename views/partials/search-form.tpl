{{/* Search box. Pre-filled with .Location when the page has one (error page). */}}
<form class="search-pill" action="/search" method="get" role="search">
  <label class="visually-hidden" for="location">Where Are You Traveling To?</label>
  <input class="search-pill__input" id="location" type="text" name="location" value="{{.Location}}"
         placeholder="Where Are You Traveling To?"
         maxlength="100" autocomplete="off" required>
  <button class="search-pill__button" type="submit">Search</button>
</form>