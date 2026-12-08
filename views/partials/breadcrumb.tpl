{{/* Expects .Breadcrumbs: the list built by the activities controller.
     Every crumb links to its slug URL, the current one too */}}
<nav class="breadcrumb" aria-label="Breadcrumb">
  <ol class="breadcrumb__list">
    <li class="breadcrumb__item"><a href="/">Top Destinations</a></li>
    {{range .Breadcrumbs}}
      <li class="breadcrumb__item"><a href="{{.Href}}"{{if .Current}} aria-current="page"{{end}}>{{.Name}}</a></li>
    {{end}}
  </ol>
</nav>