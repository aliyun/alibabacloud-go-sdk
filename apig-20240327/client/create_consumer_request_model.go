// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateConsumerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAkSkIdentityConfigs(v []*AkSkIdentityConfig) *CreateConsumerRequest
	GetAkSkIdentityConfigs() []*AkSkIdentityConfig
	SetApikeyIdentityConfig(v *ApiKeyIdentityConfig) *CreateConsumerRequest
	GetApikeyIdentityConfig() *ApiKeyIdentityConfig
	SetDescription(v string) *CreateConsumerRequest
	GetDescription() *string
	SetEnable(v bool) *CreateConsumerRequest
	GetEnable() *bool
	SetExpireAt(v int64) *CreateConsumerRequest
	GetExpireAt() *int64
	SetExtInfo(v string) *CreateConsumerRequest
	GetExtInfo() *string
	SetGatewayType(v string) *CreateConsumerRequest
	GetGatewayType() *string
	SetJwtIdentityConfig(v *JwtIdentityConfig) *CreateConsumerRequest
	GetJwtIdentityConfig() *JwtIdentityConfig
	SetName(v string) *CreateConsumerRequest
	GetName() *string
	SetClientToken(v string) *CreateConsumerRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateConsumerRequest
	GetDryRun() *bool
}

type CreateConsumerRequest struct {
	// The list of AK/SK identity configurations.
	AkSkIdentityConfigs []*AkSkIdentityConfig `json:"akSkIdentityConfigs,omitempty" xml:"akSkIdentityConfigs,omitempty" type:"Repeated"`
	// The API key authentication identity configuration.
	ApikeyIdentityConfig *ApiKeyIdentityConfig `json:"apikeyIdentityConfig,omitempty" xml:"apikeyIdentityConfig,omitempty"`
	// The description of the consumer.
	//
	// example:
	//
	// consumer for test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether to enable the consumer.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The expiration time of the consumer, in UTC UNIX seconds. The value must be a positive integer and later than the current time. If this parameter is not specified, the consumer is permanently valid. The API key, JWT, and HMAC of the same consumer share this expiration time. Milliseconds are not automatically converted.
	//
	// example:
	//
	// 1893456000
	ExpireAt *int64 `json:"expireAt,omitempty" xml:"expireAt,omitempty"`
	// The extended information of the consumer. The value is saved as a raw string and can be up to 65,535 UTF-8 bytes in length. If this parameter is omitted, no extended information is configured.
	//
	// example:
	//
	// partner-a
	ExtInfo *string `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	// The gateway type. Valid values:
	//
	// - API: consumer of a cloud-native API gateway
	//
	// - AI: consumer of an AI gateway
	//
	// example:
	//
	// API
	GatewayType *string `json:"gatewayType,omitempty" xml:"gatewayType,omitempty"`
	// The JWT identity configuration.
	JwtIdentityConfig *JwtIdentityConfig `json:"jwtIdentityConfig,omitempty" xml:"jwtIdentityConfig,omitempty"`
	// The name of the consumer.
	//
	// example:
	//
	// test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The idempotency token. The caller generates a globally unique value, such as a UUID, with a maximum length of 64 characters. Within approximately 24 hours after the first request succeeds, a repeated request with the same ClientToken and identical request parameters directly returns the consumer ID created in the first request without creating a new consumer. If the request parameters are different, an IdempotentParameterMismatch error is returned. If the first request is still being processed, an IdempotentProcessing error is returned. If this parameter is not specified, idempotency control is disabled, and the behavior is the same as that of the existing version.
	//
	// example:
	//
	// 5f7a2c1e-9b3d-4e8f-a1c6-0d2b8e4f7a13
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Specifies whether to perform a dry run. If you set this parameter to true, the system performs the same parameter, permission, IAM, resource policy, resource existence, and business rule checks as a real creation request. However, the system does not create the consumer, write data to the database, create or delete a SecretRef, or cause side effects such as generating audit logs. If this parameter is not specified or is set to false, the behavior is the same as that of the existing version.
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
}

func (s CreateConsumerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateConsumerRequest) GoString() string {
	return s.String()
}

func (s *CreateConsumerRequest) GetAkSkIdentityConfigs() []*AkSkIdentityConfig {
	return s.AkSkIdentityConfigs
}

func (s *CreateConsumerRequest) GetApikeyIdentityConfig() *ApiKeyIdentityConfig {
	return s.ApikeyIdentityConfig
}

func (s *CreateConsumerRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateConsumerRequest) GetEnable() *bool {
	return s.Enable
}

func (s *CreateConsumerRequest) GetExpireAt() *int64 {
	return s.ExpireAt
}

func (s *CreateConsumerRequest) GetExtInfo() *string {
	return s.ExtInfo
}

func (s *CreateConsumerRequest) GetGatewayType() *string {
	return s.GatewayType
}

func (s *CreateConsumerRequest) GetJwtIdentityConfig() *JwtIdentityConfig {
	return s.JwtIdentityConfig
}

func (s *CreateConsumerRequest) GetName() *string {
	return s.Name
}

func (s *CreateConsumerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateConsumerRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateConsumerRequest) SetAkSkIdentityConfigs(v []*AkSkIdentityConfig) *CreateConsumerRequest {
	s.AkSkIdentityConfigs = v
	return s
}

func (s *CreateConsumerRequest) SetApikeyIdentityConfig(v *ApiKeyIdentityConfig) *CreateConsumerRequest {
	s.ApikeyIdentityConfig = v
	return s
}

func (s *CreateConsumerRequest) SetDescription(v string) *CreateConsumerRequest {
	s.Description = &v
	return s
}

func (s *CreateConsumerRequest) SetEnable(v bool) *CreateConsumerRequest {
	s.Enable = &v
	return s
}

func (s *CreateConsumerRequest) SetExpireAt(v int64) *CreateConsumerRequest {
	s.ExpireAt = &v
	return s
}

func (s *CreateConsumerRequest) SetExtInfo(v string) *CreateConsumerRequest {
	s.ExtInfo = &v
	return s
}

func (s *CreateConsumerRequest) SetGatewayType(v string) *CreateConsumerRequest {
	s.GatewayType = &v
	return s
}

func (s *CreateConsumerRequest) SetJwtIdentityConfig(v *JwtIdentityConfig) *CreateConsumerRequest {
	s.JwtIdentityConfig = v
	return s
}

func (s *CreateConsumerRequest) SetName(v string) *CreateConsumerRequest {
	s.Name = &v
	return s
}

func (s *CreateConsumerRequest) SetClientToken(v string) *CreateConsumerRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateConsumerRequest) SetDryRun(v bool) *CreateConsumerRequest {
	s.DryRun = &v
	return s
}

func (s *CreateConsumerRequest) Validate() error {
	if s.AkSkIdentityConfigs != nil {
		for _, item := range s.AkSkIdentityConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ApikeyIdentityConfig != nil {
		if err := s.ApikeyIdentityConfig.Validate(); err != nil {
			return err
		}
	}
	if s.JwtIdentityConfig != nil {
		if err := s.JwtIdentityConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}
