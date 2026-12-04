package livemap

import (
	"github.com/leNicDev/retromc/addon"
	"github.com/leNicDev/retromc/level"
)

// beta-map's live layer as a retromc addon: players.json for the page's player dots (LIVEMAP_DIR), and saving
// changed chunks every few minutes (MAP_SAVE_MINUTES) so the drawn map keeps up. Both off unless set.
func init() {
	addon.Register(&addon.Addon{Name: "livemap", Load: func(w *level.World) { startLivemap(w) }})
}
