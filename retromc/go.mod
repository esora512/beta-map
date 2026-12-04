module github.com/esora512/beta-map/retromc

go 1.25.0

require github.com/leNicDev/retromc v0.0.0

require golang.org/x/text v0.3.5 // indirect

// for working on this next to a retromc checkout (../../retromc); ignored when retromc builds with this addon
replace github.com/leNicDev/retromc => ../../retromc
