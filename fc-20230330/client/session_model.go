// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSession interface {
	dara.Model
	String() string
	GoString() string
	SetAllowInternetAccess(v bool) *Session
	GetAllowInternetAccess() *bool
	SetAutoPauseFileSystemOnly(v bool) *Session
	GetAutoPauseFileSystemOnly() *bool
	SetContainerId(v string) *Session
	GetContainerId() *string
	SetCreatedTime(v string) *Session
	GetCreatedTime() *string
	SetDisableSessionIdReuse(v bool) *Session
	GetDisableSessionIdReuse() *bool
	SetEnableAutoPause(v bool) *Session
	GetEnableAutoPause() *bool
	SetEnableAutoResume(v bool) *Session
	GetEnableAutoResume() *bool
	SetFunctionName(v string) *Session
	GetFunctionName() *string
	SetJuiceFsConfig(v *JuiceFsConfig) *Session
	GetJuiceFsConfig() *JuiceFsConfig
	SetLastModifiedTime(v string) *Session
	GetLastModifiedTime() *string
	SetNasConfig(v *NASConfig) *Session
	GetNasConfig() *NASConfig
	SetNetwork(v *CreateSessionNetworkConfig) *Session
	GetNetwork() *CreateSessionNetworkConfig
	SetOssMountConfig(v *OSSMountConfig) *Session
	GetOssMountConfig() *OSSMountConfig
	SetPausedExpirationSeconds(v int64) *Session
	GetPausedExpirationSeconds() *int64
	SetPolarFsConfig(v *PolarFsConfig) *Session
	GetPolarFsConfig() *PolarFsConfig
	SetQualifier(v string) *Session
	GetQualifier() *string
	SetSessionAffinityType(v string) *Session
	GetSessionAffinityType() *string
	SetSessionId(v string) *Session
	GetSessionId() *string
	SetSessionIdleTimeoutInSeconds(v int64) *Session
	GetSessionIdleTimeoutInSeconds() *int64
	SetSessionStatus(v string) *Session
	GetSessionStatus() *string
	SetSessionTTLInSeconds(v int64) *Session
	GetSessionTTLInSeconds() *int64
	SetSnapshotExpirationSeconds(v int64) *Session
	GetSnapshotExpirationSeconds() *int64
	SetTrafficAccessToken(v string) *Session
	GetTrafficAccessToken() *string
}

type Session struct {
	// Specifies whether to allow the session to access the Internet.
	AllowInternetAccess *bool `json:"allowInternetAccess,omitempty" xml:"allowInternetAccess,omitempty"`
	// Specifies whether to save only the file system during auto-pause.
	AutoPauseFileSystemOnly *bool `json:"autoPauseFileSystemOnly,omitempty" xml:"autoPauseFileSystemOnly,omitempty"`
	// The instance ID of the function associated with the session.
	//
	// example:
	//
	// c-68999e02-16a1955c-d2a03d1ccs
	ContainerId *string `json:"containerId,omitempty" xml:"containerId,omitempty"`
	// The time when the session was created.
	//
	// example:
	//
	// 2025-04-01T08:15:27Z
	CreatedTime *string `json:"createdTime,omitempty" xml:"createdTime,omitempty"`
	// Specifies whether to disable session ID reuse. Default value: false. A value of false indicates that after a session expires, you can continue to send requests with the same session ID, and the system treats it as a new session and binds it to a new instance. A value of true indicates that the session ID cannot be reused after the session expires.
	//
	// example:
	//
	// false
	DisableSessionIdReuse *bool `json:"disableSessionIdReuse,omitempty" xml:"disableSessionIdReuse,omitempty"`
	// Specifies whether to enable auto-pause for the session.
	EnableAutoPause *bool `json:"enableAutoPause,omitempty" xml:"enableAutoPause,omitempty"`
	// Specifies whether to enable auto-resume for the session.
	EnableAutoResume *bool `json:"enableAutoResume,omitempty" xml:"enableAutoResume,omitempty"`
	// The name of the function to which the session belongs.
	//
	// example:
	//
	// functionName1
	FunctionName *string `json:"functionName,omitempty" xml:"functionName,omitempty"`
	// The JuiceFS mount configuration.
	JuiceFsConfig *JuiceFsConfig `json:"juiceFsConfig,omitempty" xml:"juiceFsConfig,omitempty"`
	// The time when the session was last updated.
	//
	// example:
	//
	// 2025-04-01T18:15:27Z
	LastModifiedTime *string `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	// The NAS configuration. After this configuration is applied, the instance associated with the session can access specified NAS resources.
	NasConfig *NASConfig `json:"nasConfig,omitempty" xml:"nasConfig,omitempty"`
	// The network configuration of the session.
	Network *CreateSessionNetworkConfig `json:"network,omitempty" xml:"network,omitempty"`
	// The OSS mount configuration, which allows the associated function instance to access specified OSS resources.
	OssMountConfig *OSSMountConfig `json:"ossMountConfig,omitempty" xml:"ossMountConfig,omitempty"`
	// The retention duration for the session in deep hibernation, in seconds. The minimum value is 600. The timing starts each time the session successfully enters deep hibernation. If not configured, this field may not be returned.
	//
	// example:
	//
	// 600
	PausedExpirationSeconds *int64 `json:"pausedExpirationSeconds,omitempty" xml:"pausedExpirationSeconds,omitempty"`
	// The PolarFS mount configuration, which allows the associated function instance to access specified PolarFS resources.
	PolarFsConfig *PolarFsConfig `json:"polarFsConfig,omitempty" xml:"polarFsConfig,omitempty"`
	// The qualifier passed when the session is created. If not specified, the default value LATEST is used.
	//
	// example:
	//
	// AliasName1
	Qualifier *string `json:"qualifier,omitempty" xml:"qualifier,omitempty"`
	// The session affinity type.
	//
	// example:
	//
	// HEADER_FIELD
	SessionAffinityType *string `json:"sessionAffinityType,omitempty" xml:"sessionAffinityType,omitempty"`
	// The unique identifier of the function session.
	//
	// example:
	//
	// 81f70ae156904eb9b7d43e12f511fe58
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The idle timeout of the session.
	//
	// example:
	//
	// 1800
	SessionIdleTimeoutInSeconds *int64 `json:"sessionIdleTimeoutInSeconds,omitempty" xml:"sessionIdleTimeoutInSeconds,omitempty"`
	// The status of the session. Valid values: Active: The session is valid. Expired: The session has expired.
	//
	// example:
	//
	// Active
	SessionStatus *string `json:"sessionStatus,omitempty" xml:"sessionStatus,omitempty"`
	// The maximum time-to-live (TTL) of the session.
	//
	// example:
	//
	// 21600
	SessionTTLInSeconds *int64 `json:"sessionTTLInSeconds,omitempty" xml:"sessionTTLInSeconds,omitempty"`
	// The retention duration for subsequent user snapshots saved by the session, in seconds. The minimum value is 600. Updating this policy only affects newly created user snapshots and does not modify the expiration time of existing snapshots.
	//
	// example:
	//
	// 600
	SnapshotExpirationSeconds *int64 `json:"snapshotExpirationSeconds,omitempty" xml:"snapshotExpirationSeconds,omitempty"`
	// The traffic access token of the session.
	//
	// example:
	//
	// example-traffic-access-token
	TrafficAccessToken *string `json:"trafficAccessToken,omitempty" xml:"trafficAccessToken,omitempty"`
}

func (s Session) String() string {
	return dara.Prettify(s)
}

func (s Session) GoString() string {
	return s.String()
}

func (s *Session) GetAllowInternetAccess() *bool {
	return s.AllowInternetAccess
}

func (s *Session) GetAutoPauseFileSystemOnly() *bool {
	return s.AutoPauseFileSystemOnly
}

func (s *Session) GetContainerId() *string {
	return s.ContainerId
}

func (s *Session) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *Session) GetDisableSessionIdReuse() *bool {
	return s.DisableSessionIdReuse
}

func (s *Session) GetEnableAutoPause() *bool {
	return s.EnableAutoPause
}

func (s *Session) GetEnableAutoResume() *bool {
	return s.EnableAutoResume
}

func (s *Session) GetFunctionName() *string {
	return s.FunctionName
}

func (s *Session) GetJuiceFsConfig() *JuiceFsConfig {
	return s.JuiceFsConfig
}

func (s *Session) GetLastModifiedTime() *string {
	return s.LastModifiedTime
}

func (s *Session) GetNasConfig() *NASConfig {
	return s.NasConfig
}

func (s *Session) GetNetwork() *CreateSessionNetworkConfig {
	return s.Network
}

func (s *Session) GetOssMountConfig() *OSSMountConfig {
	return s.OssMountConfig
}

func (s *Session) GetPausedExpirationSeconds() *int64 {
	return s.PausedExpirationSeconds
}

func (s *Session) GetPolarFsConfig() *PolarFsConfig {
	return s.PolarFsConfig
}

func (s *Session) GetQualifier() *string {
	return s.Qualifier
}

func (s *Session) GetSessionAffinityType() *string {
	return s.SessionAffinityType
}

func (s *Session) GetSessionId() *string {
	return s.SessionId
}

func (s *Session) GetSessionIdleTimeoutInSeconds() *int64 {
	return s.SessionIdleTimeoutInSeconds
}

func (s *Session) GetSessionStatus() *string {
	return s.SessionStatus
}

func (s *Session) GetSessionTTLInSeconds() *int64 {
	return s.SessionTTLInSeconds
}

func (s *Session) GetSnapshotExpirationSeconds() *int64 {
	return s.SnapshotExpirationSeconds
}

func (s *Session) GetTrafficAccessToken() *string {
	return s.TrafficAccessToken
}

func (s *Session) SetAllowInternetAccess(v bool) *Session {
	s.AllowInternetAccess = &v
	return s
}

func (s *Session) SetAutoPauseFileSystemOnly(v bool) *Session {
	s.AutoPauseFileSystemOnly = &v
	return s
}

func (s *Session) SetContainerId(v string) *Session {
	s.ContainerId = &v
	return s
}

func (s *Session) SetCreatedTime(v string) *Session {
	s.CreatedTime = &v
	return s
}

func (s *Session) SetDisableSessionIdReuse(v bool) *Session {
	s.DisableSessionIdReuse = &v
	return s
}

func (s *Session) SetEnableAutoPause(v bool) *Session {
	s.EnableAutoPause = &v
	return s
}

func (s *Session) SetEnableAutoResume(v bool) *Session {
	s.EnableAutoResume = &v
	return s
}

func (s *Session) SetFunctionName(v string) *Session {
	s.FunctionName = &v
	return s
}

func (s *Session) SetJuiceFsConfig(v *JuiceFsConfig) *Session {
	s.JuiceFsConfig = v
	return s
}

func (s *Session) SetLastModifiedTime(v string) *Session {
	s.LastModifiedTime = &v
	return s
}

func (s *Session) SetNasConfig(v *NASConfig) *Session {
	s.NasConfig = v
	return s
}

func (s *Session) SetNetwork(v *CreateSessionNetworkConfig) *Session {
	s.Network = v
	return s
}

func (s *Session) SetOssMountConfig(v *OSSMountConfig) *Session {
	s.OssMountConfig = v
	return s
}

func (s *Session) SetPausedExpirationSeconds(v int64) *Session {
	s.PausedExpirationSeconds = &v
	return s
}

func (s *Session) SetPolarFsConfig(v *PolarFsConfig) *Session {
	s.PolarFsConfig = v
	return s
}

func (s *Session) SetQualifier(v string) *Session {
	s.Qualifier = &v
	return s
}

func (s *Session) SetSessionAffinityType(v string) *Session {
	s.SessionAffinityType = &v
	return s
}

func (s *Session) SetSessionId(v string) *Session {
	s.SessionId = &v
	return s
}

func (s *Session) SetSessionIdleTimeoutInSeconds(v int64) *Session {
	s.SessionIdleTimeoutInSeconds = &v
	return s
}

func (s *Session) SetSessionStatus(v string) *Session {
	s.SessionStatus = &v
	return s
}

func (s *Session) SetSessionTTLInSeconds(v int64) *Session {
	s.SessionTTLInSeconds = &v
	return s
}

func (s *Session) SetSnapshotExpirationSeconds(v int64) *Session {
	s.SnapshotExpirationSeconds = &v
	return s
}

func (s *Session) SetTrafficAccessToken(v string) *Session {
	s.TrafficAccessToken = &v
	return s
}

func (s *Session) Validate() error {
	if s.JuiceFsConfig != nil {
		if err := s.JuiceFsConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NasConfig != nil {
		if err := s.NasConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	if s.OssMountConfig != nil {
		if err := s.OssMountConfig.Validate(); err != nil {
			return err
		}
	}
	if s.PolarFsConfig != nil {
		if err := s.PolarFsConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}
