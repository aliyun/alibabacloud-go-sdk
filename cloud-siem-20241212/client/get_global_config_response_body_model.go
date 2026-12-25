// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGlobalConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGlobalConfig(v *GetGlobalConfigResponseBodyGlobalConfig) *GetGlobalConfigResponseBody
	GetGlobalConfig() *GetGlobalConfigResponseBodyGlobalConfig
	SetRequestId(v string) *GetGlobalConfigResponseBody
	GetRequestId() *string
}

type GetGlobalConfigResponseBody struct {
	// The queried global configuration.
	GlobalConfig *GetGlobalConfigResponseBodyGlobalConfig `json:"GlobalConfig,omitempty" xml:"GlobalConfig,omitempty" type:"Struct"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetGlobalConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGlobalConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetGlobalConfigResponseBody) GetGlobalConfig() *GetGlobalConfigResponseBodyGlobalConfig {
	return s.GlobalConfig
}

func (s *GetGlobalConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGlobalConfigResponseBody) SetGlobalConfig(v *GetGlobalConfigResponseBodyGlobalConfig) *GetGlobalConfigResponseBody {
	s.GlobalConfig = v
	return s
}

func (s *GetGlobalConfigResponseBody) SetRequestId(v string) *GetGlobalConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGlobalConfigResponseBody) Validate() error {
	if s.GlobalConfig != nil {
		if err := s.GlobalConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGlobalConfigResponseBodyGlobalConfig struct {
	// The name of the configuration item queried in this request.
	//
	// example:
	//
	// observability_config
	GlobalConfigName *string `json:"GlobalConfigName,omitempty" xml:"GlobalConfigName,omitempty"`
	// The value of the configuration item. The observability configuration is returned as a JSON object string. This value may be empty if the configuration item does not have a corresponding value.
	//
	// example:
	//
	// {"observabilityEnabled":true,"healthObservabilityEnabled":true,"meteringObservabilityEnabled":false,"observabilityTtl":30,"observabilityLang":"zh","observabilityRegionId":"cn-hangzhou"}
	GlobalConfigValue *string `json:"GlobalConfigValue,omitempty" xml:"GlobalConfigValue,omitempty"`
}

func (s GetGlobalConfigResponseBodyGlobalConfig) String() string {
	return dara.Prettify(s)
}

func (s GetGlobalConfigResponseBodyGlobalConfig) GoString() string {
	return s.String()
}

func (s *GetGlobalConfigResponseBodyGlobalConfig) GetGlobalConfigName() *string {
	return s.GlobalConfigName
}

func (s *GetGlobalConfigResponseBodyGlobalConfig) GetGlobalConfigValue() *string {
	return s.GlobalConfigValue
}

func (s *GetGlobalConfigResponseBodyGlobalConfig) SetGlobalConfigName(v string) *GetGlobalConfigResponseBodyGlobalConfig {
	s.GlobalConfigName = &v
	return s
}

func (s *GetGlobalConfigResponseBodyGlobalConfig) SetGlobalConfigValue(v string) *GetGlobalConfigResponseBodyGlobalConfig {
	s.GlobalConfigValue = &v
	return s
}

func (s *GetGlobalConfigResponseBodyGlobalConfig) Validate() error {
	return dara.Validate(s)
}
