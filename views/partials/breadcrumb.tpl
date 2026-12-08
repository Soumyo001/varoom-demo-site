{{/* Expects .Breadcrumbs: the list built by the activities controller. */}}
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