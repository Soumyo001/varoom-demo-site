{{/* One tour card. Expects a single activity (models.Activity) as the dot. */}}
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