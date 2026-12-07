<section class="search-band">
  <h1 class="search-band__title">Find Activities and Things To Do</h1>
  <p class="search-band__text">Tours, attractions and experiences in thousands of destinations.</p>

  <form class="search-pill" action="/search" method="get" role="search">
    <label class="visually-hidden" for="location">Where Are You Traveling To?</label>
    <input class="search-pill__input" id="location" type="text" name="location"
           placeholder="Where Are You Traveling To?"
           maxlength="100" autocomplete="off" required>
    <button class="search-pill__button" type="submit">Search</button>
  </form>
</section>