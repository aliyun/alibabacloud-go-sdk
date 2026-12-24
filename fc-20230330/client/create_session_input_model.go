// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionInput interface {
	dara.Model
	String() string
	GoString() string
	SetAllowInternetAccess(v bool) *CreateSessionInput
	GetAllowInternetAccess() *bool
	SetAutoPauseFileSystemOnly(v bool) *CreateSessionInput
	GetAutoPauseFileSystemOnly() *bool
	SetDisableSessionIdReuse(v bool) *CreateSessionInput
	GetDisableSessionIdReuse() *bool
	SetEnableAutoPause(v bool) *CreateSessionInput
	GetEnableAutoPause() *bool
	SetEnableAutoResume(v bool) *CreateSessionInput
	GetEnableAutoResume() *bool
	SetJuiceFsConfig(v *JuiceFsConfig) *CreateSessionInput
	GetJuiceFsConfig() *JuiceFsConfig
	SetNasConfig(v *NASConfig) *CreateSessionInput
	GetNasConfig() *NASConfig
	SetNetwork(v *CreateSessionNetworkConfig) *CreateSessionInput
	GetNetwork() *CreateSessionNetworkConfig
	SetOssMountConfig(v *OSSMountConfig) *CreateSessionInput
	GetOssMountConfig() *OSSMountConfig
	SetPausedExpirationSeconds(v int64) *CreateSessionInput
	GetPausedExpirationSeconds() *int64
	SetPolarFsConfig(v *PolarFsConfig) *CreateSessionInput
	GetPolarFsConfig() *PolarFsConfig
	SetSessionId(v string) *CreateSessionInput
	GetSessionId() *string
	SetSessionIdleTimeoutInSeconds(v int64) *CreateSessionInput
	GetSessionIdleTimeoutInSeconds() *int64
	SetSessionTTLInSeconds(v int64) *CreateSessionInput
	GetSessionTTLInSeconds() *int64
	SetSnapshotExpirationSeconds(v int64) *CreateSessionInput
	GetSnapshotExpirationSeconds() *int64
	SetSnapshotId(v string) *CreateSessionInput
	GetSnapshotId() *string
}

type CreateSessionInput struct {
	// Specifies whether to allow the session to access the Internet.
	AllowInternetAccess *bool `json:"allowInternetAccess,omitempty" xml:"allowInternetAccess,omitempty"`
	// Specifies whether to save only the file system during auto-pause.
	AutoPauseFileSystemOnly *bool `json:"autoPauseFileSystemOnly,omitempty" xml:"autoPauseFileSystemOnly,omitempty"`
	// Specifies whether to disable session ID reuse. Default value: false. A value of false indicates that after a session expires, you can continue to send requests with the same session ID. The system treats the request as a new session and binds it to a new instance. A value of true indicates that the session ID cannot be reused after the session expires.
	//
	// example:
	//
	// false
	DisableSessionIdReuse *bool `json:"disableSessionIdReuse,omitempty" xml:"disableSessionIdReuse,omitempty"`
	// Specifies whether to enable automatic session pause.
	EnableAutoPause *bool `json:"enableAutoPause,omitempty" xml:"enableAutoPause,omitempty"`
	// Specifies whether to enable automatic session resume.
	EnableAutoResume *bool `json:"enableAutoResume,omitempty" xml:"enableAutoResume,omitempty"`
	// The JuiceFS mount configuration.
	JuiceFsConfig *JuiceFsConfig `json:"juiceFsConfig,omitempty" xml:"juiceFsConfig,omitempty"`
	// The NAS configuration. If configured, the instance associated with the session can access the specified NAS resources.
	NasConfig *NASConfig `json:"nasConfig,omitempty" xml:"nasConfig,omitempty"`
	// The network configuration used when creating the session.
	Network *CreateSessionNetworkConfig `json:"network,omitempty" xml:"network,omitempty"`
	// The OSS configuration. If configured, the instance associated with the session can access the specified OSS resources.
	OssMountConfig *OSSMountConfig `json:"ossMountConfig,omitempty" xml:"ossMountConfig,omitempty"`
	// The deep hibernation retention period, in seconds.
	//
	// example:
	//
	// 86400
	PausedExpirationSeconds *int64 `json:"pausedExpirationSeconds,omitempty" xml:"pausedExpirationSeconds,omitempty"`
	// The PolarFS configuration. If configured, the instance associated with the session can access the specified PolarFS resources.
	PolarFsConfig *PolarFsConfig `json:"polarFsConfig,omitempty" xml:"polarFsConfig,omitempty"`
	// The custom session ID. If you do not specify this parameter, the server generates a session ID. If you specify this parameter, the specified value is used as the session ID. This parameter applies only to the HEADER_FIELD affinity mode. Format requirements: The length is limited to 0 to 64 characters. The first character must be **a-zA-Z0-9_**, and subsequent characters can be **a-zA-Z0-9_-**.
	//
	// example:
	//
	// custom-test-session-id
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The session idle timeout.
	//
	// example:
	//
	// 1800
	SessionIdleTimeoutInSeconds *int64 `json:"sessionIdleTimeoutInSeconds,omitempty" xml:"sessionIdleTimeoutInSeconds,omitempty"`
	// The session TTL.
	//
	// example:
	//
	// 21600
	SessionTTLInSeconds *int64 `json:"sessionTTLInSeconds,omitempty" xml:"sessionTTLInSeconds,omitempty"`
	// The user snapshot retention period, in seconds.
	//
	// example:
	//
	// 604800
	SnapshotExpirationSeconds *int64 `json:"snapshotExpirationSeconds,omitempty" xml:"snapshotExpirationSeconds,omitempty"`
	// The snapshot ID, which is generated by the server as a standard UUID string.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	SnapshotId *string `json:"snapshotId,omitempty" xml:"snapshotId,omitempty"`
}

func (s CreateSessionInput) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionInput) GoString() string {
	return s.String()
}

func (s *CreateSessionInput) GetAllowInternetAccess() *bool {
	return s.AllowInternetAccess
}

func (s *CreateSessionInput) GetAutoPauseFileSystemOnly() *bool {
	return s.AutoPauseFileSystemOnly
}

func (s *CreateSessionInput) GetDisableSessionIdReuse() *bool {
	return s.DisableSessionIdReuse
}

func (s *CreateSessionInput) GetEnableAutoPause() *bool {
	return s.EnableAutoPause
}

func (s *CreateSessionInput) GetEnableAutoResume() *bool {
	return s.EnableAutoResume
}

func (s *CreateSessionInput) GetJuiceFsConfig() *JuiceFsConfig {
	return s.JuiceFsConfig
}

func (s *CreateSessionInput) GetNasConfig() *NASConfig {
	return s.NasConfig
}

func (s *CreateSessionInput) GetNetwork() *CreateSessionNetworkConfig {
	return s.Network
}

func (s *CreateSessionInput) GetOssMountConfig() *OSSMountConfig {
	return s.OssMountConfig
}

func (s *CreateSessionInput) GetPausedExpirationSeconds() *int64 {
	return s.PausedExpirationSeconds
}

func (s *CreateSessionInput) GetPolarFsConfig() *PolarFsConfig {
	return s.PolarFsConfig
}

func (s *CreateSessionInput) GetSessionId() *string {
	return s.SessionId
}

func (s *CreateSessionInput) GetSessionIdleTimeoutInSeconds() *int64 {
	return s.SessionIdleTimeoutInSeconds
}

func (s *CreateSessionInput) GetSessionTTLInSeconds() *int64 {
	return s.SessionTTLInSeconds
}

func (s *CreateSessionInput) GetSnapshotExpirationSeconds() *int64 {
	return s.SnapshotExpirationSeconds
}

func (s *CreateSessionInput) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *CreateSessionInput) SetAllowInternetAccess(v bool) *CreateSessionInput {
	s.AllowInternetAccess = &v
	return s
}

func (s *CreateSessionInput) SetAutoPauseFileSystemOnly(v bool) *CreateSessionInput {
	s.AutoPauseFileSystemOnly = &v
	return s
}

func (s *CreateSessionInput) SetDisableSessionIdReuse(v bool) *CreateSessionInput {
	s.DisableSessionIdReuse = &v
	return s
}

func (s *CreateSessionInput) SetEnableAutoPause(v bool) *CreateSessionInput {
	s.EnableAutoPause = &v
	return s
}

func (s *CreateSessionInput) SetEnableAutoResume(v bool) *CreateSessionInput {
	s.EnableAutoResume = &v
	return s
}

func (s *CreateSessionInput) SetJuiceFsConfig(v *JuiceFsConfig) *CreateSessionInput {
	s.JuiceFsConfig = v
	return s
}

func (s *CreateSessionInput) SetNasConfig(v *NASConfig) *CreateSessionInput {
	s.NasConfig = v
	return s
}

func (s *CreateSessionInput) SetNetwork(v *CreateSessionNetworkConfig) *CreateSessionInput {
	s.Network = v
	return s
}

func (s *CreateSessionInput) SetOssMountConfig(v *OSSMountConfig) *CreateSessionInput {
	s.OssMountConfig = v
	return s
}

func (s *CreateSessionInput) SetPausedExpirationSeconds(v int64) *CreateSessionInput {
	s.PausedExpirationSeconds = &v
	return s
}

func (s *CreateSessionInput) SetPolarFsConfig(v *PolarFsConfig) *CreateSessionInput {
	s.PolarFsConfig = v
	return s
}

func (s *CreateSessionInput) SetSessionId(v string) *CreateSessionInput {
	s.SessionId = &v
	return s
}

func (s *CreateSessionInput) SetSessionIdleTimeoutInSeconds(v int64) *CreateSessionInput {
	s.SessionIdleTimeoutInSeconds = &v
	return s
}

func (s *CreateSessionInput) SetSessionTTLInSeconds(v int64) *CreateSessionInput {
	s.SessionTTLInSeconds = &v
	return s
}

func (s *CreateSessionInput) SetSnapshotExpirationSeconds(v int64) *CreateSessionInput {
	s.SnapshotExpirationSeconds = &v
	return s
}

func (s *CreateSessionInput) SetSnapshotId(v string) *CreateSessionInput {
	s.SnapshotId = &v
	return s
}

func (s *CreateSessionInput) Validate() error {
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
