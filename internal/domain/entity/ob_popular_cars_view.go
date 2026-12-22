package entity

// OBPopularCarStat is one car's usage count within a style group.
type OBPopularCarStat struct {
	Name  string
	Count int
}

// OBPopularCarsStyleGroup groups cars by driving style (e.g. DH, HC), sorted by count
// descending.
type OBPopularCarsStyleGroup struct {
	Style string
	Cars  []OBPopularCarStat
}

// OBPopularCarsSpecGroup groups styles under a base spec, with styles sorted for stable
// output.
type OBPopularCarsSpecGroup struct {
	BaseSpec string
	Styles   []OBPopularCarsStyleGroup
}

// OBPopularCarsView is the aggregated "most used cars in Online Battle" result: base
// spec -> style -> cars, already counted and sorted, plus the sampling context.
type OBPopularCarsView struct {
	Round        int
	TotalSampled int
	CalcDate     string
	Specs        []OBPopularCarsSpecGroup
}
