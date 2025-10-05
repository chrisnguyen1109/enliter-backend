package enum

type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
)

type Scope string

const (
	ScopeSystem       Scope = "system"
	ScopeOrganization Scope = "organization"
	ScopeWorkspace    Scope = "workspace"
)

type UserStatus string

const (
	UserStatusPending     UserStatus = "pending"
	UserStatusActive      UserStatus = "active"
	UserStatusDeactivated UserStatus = "deactivated"
)

type GormLogLevel int

const (
	GormLogSilent GormLogLevel = iota + 1
	GormLogError
	GormLogWarn
	GormLogInfo
)

var gormLogLevelName = map[GormLogLevel]string{
	GormLogSilent: "silent",
	GormLogError:  "error",
	GormLogWarn:   "warn",
	GormLogInfo:   "info",
}

func (e GormLogLevel) String() string {
	return gormLogLevelName[e]
}
