package go4rest

import "gorm.io/gorm"

// ViewSetConfig contains the settings shared by ViewSets of all model types.
type ViewSetConfig struct {
	Authorizer           Authorizer
	PermissionModel      string
	FullSaveAssociations bool
}

// ViewSetOption configures a ViewSet during construction. An initialization
// error stops construction with a panic, rather than leaving a public ViewSet.
type ViewSetOption func(*gorm.DB, *ViewSetConfig) error

// FullSaveAssociations controls automatic association writes on public ViewSets.
// By default POST uses GORM's Create behavior and PUT fully updates associations.
// Protected ViewSets always omit associations.
func FullSaveAssociations(enabled bool) ViewSetOption {
	return func(_ *gorm.DB, config *ViewSetConfig) error {
		config.FullSaveAssociations = enabled
		return nil
	}
}
