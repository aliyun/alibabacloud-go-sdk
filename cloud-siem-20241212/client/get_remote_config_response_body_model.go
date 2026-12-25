// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRemoteConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRemoteConfig(v *GetRemoteConfigResponseBodyRemoteConfig) *GetRemoteConfigResponseBody
	GetRemoteConfig() *GetRemoteConfigResponseBodyRemoteConfig
	SetRequestId(v string) *GetRemoteConfigResponseBody
	GetRequestId() *string
}

type GetRemoteConfigResponseBody struct {
	// The resource type, query conditions, and query results.
	RemoteConfig *GetRemoteConfigResponseBodyRemoteConfig `json:"RemoteConfig,omitempty" xml:"RemoteConfig,omitempty" type:"Struct"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetRemoteConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRemoteConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetRemoteConfigResponseBody) GetRemoteConfig() *GetRemoteConfigResponseBodyRemoteConfig {
	return s.RemoteConfig
}

func (s *GetRemoteConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRemoteConfigResponseBody) SetRemoteConfig(v *GetRemoteConfigResponseBodyRemoteConfig) *GetRemoteConfigResponseBody {
	s.RemoteConfig = v
	return s
}

func (s *GetRemoteConfigResponseBody) SetRequestId(v string) *GetRemoteConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRemoteConfigResponseBody) Validate() error {
	if s.RemoteConfig != nil {
		if err := s.RemoteConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetRemoteConfigResponseBodyRemoteConfig struct {
	// The resource query conditions specified in the request, in the format of a JSON object string.
	//
	// example:
	//
	// {"regionId":"cn-hangzhou"}
	RemoteConfigParameter *string `json:"RemoteConfigParameter,omitempty" xml:"RemoteConfigParameter,omitempty"`
	// The JSON string of the query result. The content depends on the resource type. For example, when you query oss_buckets, an array of bucket names is returned.
	//
	// example:
	//
	// ["example-bucket-a","example-bucket-b"]
	RemoteConfigResult *string `json:"RemoteConfigResult,omitempty" xml:"RemoteConfigResult,omitempty"`
	// The type of resource queried in this request.
	//
	// example:
	//
	// oss_buckets
	RemoteConfigType *string `json:"RemoteConfigType,omitempty" xml:"RemoteConfigType,omitempty"`
}

func (s GetRemoteConfigResponseBodyRemoteConfig) String() string {
	return dara.Prettify(s)
}

func (s GetRemoteConfigResponseBodyRemoteConfig) GoString() string {
	return s.String()
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) GetRemoteConfigParameter() *string {
	return s.RemoteConfigParameter
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) GetRemoteConfigResult() *string {
	return s.RemoteConfigResult
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) GetRemoteConfigType() *string {
	return s.RemoteConfigType
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) SetRemoteConfigParameter(v string) *GetRemoteConfigResponseBodyRemoteConfig {
	s.RemoteConfigParameter = &v
	return s
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) SetRemoteConfigResult(v string) *GetRemoteConfigResponseBodyRemoteConfig {
	s.RemoteConfigResult = &v
	return s
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) SetRemoteConfigType(v string) *GetRemoteConfigResponseBodyRemoteConfig {
	s.RemoteConfigType = &v
	return s
}

func (s *GetRemoteConfigResponseBodyRemoteConfig) Validate() error {
	return dara.Validate(s)
}
