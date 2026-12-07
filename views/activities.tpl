{{/* ---------- Breadcrumb bar ---------- */}}
<nav class="breadcrumb" aria-label="Breadcrumb">
  <ol class="breadcrumb__list">
    <li class="breadcrumb__item"><a href="/">Top Destinations</a></li>
    {{range .Breadcrumbs}}
      {{if .Current}}
        <li class="breadcrumb__item" aria-current="page">{{.Name}}</li>
      {{else}}
        <li class="breadcrumb__item"><a href="{{.Href}}">{{.Name}}</a></li>
      {{end}}
    {{end}}
  </ol>
</nav>

{{/* ---------- Hero banner + category tabs ---------- */}}
<section class="hero">
  <img class="hero__img" src="/static/img/hero.jpg" alt="" width="1920" height="650">
  <div class="hero__overlay"></div>

  <div class="hero__content">
    <h1 class="hero__title">Activities and Things To Do in {{.LocationName}}</h1>
  </div>

  <nav class="category-tabs" aria-label="Activity categories">
    <a class="category-tabs__item" href="#top-tours">Adventure &amp; Thrill</a>
    <a class="category-tabs__item" href="#top-tours">Art &amp; Culture</a>
    <a class="category-tabs__item" href="#top-tours">Events</a>
    <a class="category-tabs__item" href="#top-tours">Family &amp; Kids</a>
    <a class="category-tabs__item" href="#top-tours">Food &amp; Drink</a>
    <a class="category-tabs__item" href="#top-tours">Group-Friendly</a>
    <a class="category-tabs__item" href="#top-tours">Multi-Day &amp; Full Day</a>
    <a class="category-tabs__item" href="#top-tours">Nature &amp; Wildlife</a>
    <a class="category-tabs__item" href="#top-tours">Outdoor &amp; Nature</a>
    <a class="category-tabs__item" href="#top-tours">Romantic &amp; Couples</a>
    <a class="category-tabs__item" href="#top-tours">Seasonal &amp; Climate-Specific</a>
    <a class="category-tabs__item" href="#top-tours">Services</a>
    <a class="category-tabs__item" href="#top-tours">Shows &amp; Entertainment</a>
    <a class="category-tabs__item" href="#top-tours">Sports</a>
    <a class="category-tabs__item" href="#top-tours">Tours &amp; Sightseeing</a>
    <a class="category-tabs__item" href="#top-tours">Transportation &amp; Rides</a>
    <a class="category-tabs__item" href="#top-tours">Water-Based</a>
    <a class="category-tabs__item" href="#top-tours">Wellness &amp; Relaxation</a>
    <a class="category-tabs__item" href="#top-tours">Workshops &amp; Learning</a>
  </nav>
</section>

{{/* ---------- Discover ---------- */}}
<section class="explore">
  <h2 class="explore__title">Discover the Best Events and Activities to Experience in {{.RegionPhrase}} with Varoom</h2>

  <p class="explore__lead">
    Discover the vibrant {{.LocationName}} area, renowned for its stunning scenery and exciting activities that cater
    to families, couples, and adventure seekers alike. From scenic tours-sightseeing to thrilling adventure-thrill
    experiences and lively shows-entertainment, {{.LocationName}} offers a diverse range of events and outdoor
    adventures perfect for creating unforgettable memories.
  </p>

  <p class="explore__body">
    In the vibrant {{.FullName}}, you'll find a perfect blend of outdoor activities, scenic sightseeing tours, and
    family-friendly adventures that showcase the area's unique character. Whether you're exploring iconic landmarks,
    enjoying thrilling experiences, or relaxing at local events, this destination offers countless ways to create
    memorable experiences. Dive into the region's local food scene or take part in outdoor nature outings-all easily
    accessible here. Discover what makes {{.FullName}} a top choice for those seeking fun, relaxation, and
    unforgettable moments.
  </p>
</section>

{{/* ---------- Key Highlights ---------- */}}
<section class="highlights-container">
  <div class="highlights">
    <h3 class="highlights__title">Key Highlights You'll Enjoy In {{.LocationName}}</h3>

    <div class="highlights__grid">
      <div>
        <img class="highlights__icon" src="/static/img/icons/nature-wildlife.svg" alt="" width="48" height="48">
        <h4 class="highlights__heading">Wildlife Viewing and Nature Tours</h4>
        <p class="highlights__text">Explore the natural beauty and vibrant wildlife of the region through guided nature tours and scenic explorations.</p>
      </div>
    </div>
  </div>
</section>

{{/* ---------- Top Tours (CSS-only horizontal scroll) ---------- */}}
<section class="top-tours-container" id="top-tours">
  <div class="top-tours">
    <h2 class="top-tours__title">Top Tours in {{.LocationName}}</h2>

    <div class="tour-carousel">
      {{range .Activities}}
      <div class="tour-slide">
        <article class="tour-card">
          <div class="tour-card__media">
            {{with imageURL .FeatureImage}}
              <img src="{{.}}" alt="" loading="lazy" width="640" height="417">
            {{else}}
              <div class="tour-card__placeholder">Photo coming soon</div>
            {{end}}
            <span class="tour-card__heart" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2"><path d="M12 20.5s-7.5-4.6-9.3-9.2C1.4 8 3.4 4.5 6.9 4.5c2.1 0 3.6 1.2 5.1 3 1.5-1.8 3-3 5.1-3 3.5 0 5.5 3.5 4.2 6.8-1.8 4.6-9.3 9.2-9.3 9.2z"/></svg>
            </span>
          </div>

          <div class="tour-card__body">
            <h3 class="tour-card__title" title="{{.Name}}">{{.Name}}</h3>

            <div class="tour-card__rating">
              {{if .ReviewScore}}
                <span class="tour-card__score">{{printf "%g" .ReviewScore}}</span>
                <span>
                  <span class="tour-card__label">{{.RatingLabel}}</span>
                  <span class="tour-card__reviews">{{.ReviewCount}} Reviews</span>
                </span>
              {{else}}
                <span class="tour-card__reviews">No reviews yet</span>
              {{end}}
            </div>

            <p class="tour-card__recommend">
              {{if ge .ReviewScore 9.0}}
                <svg class="tour-card__check" viewBox="0 0 12 12" aria-hidden="true"><path d="m2.5 6.2 2.2 2.2L9.5 3.6" fill="none" stroke="#fff" stroke-width="1.6"/></svg>
                5-Star Rating Recommendation
              {{else if .Highlight}}
                <svg class="tour-card__check" viewBox="0 0 12 12" aria-hidden="true"><path d="m2.5 6.2 2.2 2.2L9.5 3.6" fill="none" stroke="#fff" stroke-width="1.6"/></svg>
                {{.Highlight}}
              {{end}}
            </p>

            <div class="tour-card__footer">
              <div>
                <span class="tour-card__from">From</span>
                <div class="tour-card__price">US ${{printf "%.0f" .Price}}</div>
                <span class="tour-card__per">Per Person</span>
              </div>
              {{if .BookingURL}}
                <a class="btn-reserve" href="{{.BookingURL}}" target="_blank" rel="noopener noreferrer">Reserve</a>
              {{else}}
                <span class="btn-reserve btn-reserve--disabled">Unavailable</span>
              {{end}}
            </div>
          </div>
        </article>
      </div>
      {{end}}
    </div>

    <div class="top-tours__cta">
      <a class="btn-outline" href="#top-tours">Find A Tour In {{.LocationName}}</a>
    </div>
  </div>
</section>