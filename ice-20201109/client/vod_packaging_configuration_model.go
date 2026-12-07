// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVodPackagingConfiguration interface {
	dara.Model
	String() string
	GoString() string
	SetConfigurationName(v string) *VodPackagingConfiguration
	GetConfigurationName() *string
	SetCreateTime(v string) *VodPackagingConfiguration
	GetCreateTime() *string
	SetDescription(v string) *VodPackagingConfiguration
	GetDescription() *string
	SetGroupName(v string) *VodPackagingConfiguration
	GetGroupName() *string
	SetPackageConfig(v *VodPackagingConfig) *VodPackagingConfiguration
	GetPackageConfig() *VodPackagingConfig
	SetProtocol(v string) *VodPackagingConfiguration
	GetProtocol() *string
}

type VodPackagingConfiguration struct {
	// The name of the packaging configuration. The name must be unique per user, can be up to 128 characters in length, and must be in the `[A-Za-z0-9_-]+` format.
	//
	// example:
	//
	// example-config
	ConfigurationName *string `json:"ConfigurationName,omitempty" xml:"ConfigurationName,omitempty"`
	// The time when the configuration was created. This value is returned by the service.
	//
	// example:
	//
	// 2024-11-21T06:46:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the packaging configuration, which specifies the protocol, segment, or business purpose.
	//
	// example:
	//
	// HLS 6-second segment course video configuration
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the packaging group to which the configuration belongs. It can be up to 128 characters in length and must be in the `[A-Za-z0-9_-]+` format.
	//
	// example:
	//
	// example-group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The specific packaging parameters of the `VodPackagingConfig` type.
	PackageConfig *VodPackagingConfig `json:"PackageConfig,omitempty" xml:"PackageConfig,omitempty"`
	// The packaging type. Valid values:
	//
	// - HLS: HLS protocol playback format.
	//
	// - HLS_CMAF: CMAF playback format for the HLS protocol.
	//
	// - DASH: DASH protocol playback format.
	//
	// example:
	//
	// HLS
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s VodPackagingConfiguration) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingConfiguration) GoString() string {
	return s.String()
}

func (s *VodPackagingConfiguration) GetConfigurationName() *string {
	return s.ConfigurationName
}

func (s *VodPackagingConfiguration) GetCreateTime() *string {
	return s.CreateTime
}

func (s *VodPackagingConfiguration) GetDescription() *string {
	return s.Description
}

func (s *VodPackagingConfiguration) GetGroupName() *string {
	return s.GroupName
}

func (s *VodPackagingConfiguration) GetPackageConfig() *VodPackagingConfig {
	return s.PackageConfig
}

func (s *VodPackagingConfiguration) GetProtocol() *string {
	return s.Protocol
}

func (s *VodPackagingConfiguration) SetConfigurationName(v string) *VodPackagingConfiguration {
	s.ConfigurationName = &v
	return s
}

func (s *VodPackagingConfiguration) SetCreateTime(v string) *VodPackagingConfiguration {
	s.CreateTime = &v
	return s
}

func (s *VodPackagingConfiguration) SetDescription(v string) *VodPackagingConfiguration {
	s.Description = &v
	return s
}

func (s *VodPackagingConfiguration) SetGroupName(v string) *VodPackagingConfiguration {
	s.GroupName = &v
	return s
}

func (s *VodPackagingConfiguration) SetPackageConfig(v *VodPackagingConfig) *VodPackagingConfiguration {
	s.PackageConfig = v
	return s
}

func (s *VodPackagingConfiguration) SetProtocol(v string) *VodPackagingConfiguration {
	s.Protocol = &v
	return s
}

func (s *VodPackagingConfiguration) Validate() error {
	if s.PackageConfig != nil {
		if err := s.PackageConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}
