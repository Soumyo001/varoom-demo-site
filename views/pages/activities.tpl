{{template "partials/breadcrumb.tpl" .}}

{{/* ---------- Hero banner + category tabs ---------- */}}
<section class="hero">
  <img class="hero__img" src="/static/img/hero.jpg" alt="" width="1920" height="650">
  <div class="hero__overlay"></div>

  <div class="hero__content">
    <h1 class="hero__title">Activities and Things To Do in {{.LocationName}}</h1>
  </div>

  {{template "partials/category-tabs.tpl" .}}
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
        {{template "partials/tour-card.tpl" .}}
      </div>
      {{end}}
    </div>

    <div class="top-tours__cta">
      <a class="btn-outline" href="#top-tours">Find A Tour In {{.LocationName}}</a>
    </div>
  </div>
</section>