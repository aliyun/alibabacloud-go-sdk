// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRemoteConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetRemoteConfigRequest
	GetLang() *string
	SetRegionId(v string) *GetRemoteConfigRequest
	GetRegionId() *string
	SetRemoteConfigParameter(v string) *GetRemoteConfigRequest
	GetRemoteConfigParameter() *string
	SetRemoteConfigType(v string) *GetRemoteConfigRequest
	GetRemoteConfigType() *string
	SetRoleFor(v int64) *GetRemoteConfigRequest
	GetRoleFor() *int64
}

type GetRemoteConfigRequest struct {
	// The language of the response message. Set the value to zh for Chinese or en for English. Explicitly specifying this parameter is recommended.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response (CTDR) is located. Use cn-hangzhou for the Chinese mainland and ap-southeast-1 for regions outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The resource query conditions in the format of a JSON object string. When querying oss_buckets, use regionId to specify the OSS region. This parameter can be omitted when querying oss_regions. When querying kafka_topics or s3_buckets, use secretId to specify the ID of the configured credential.
	//
	// example:
	//
	// {"regionId":"cn-hangzhou"}
	RemoteConfigParameter *string `json:"RemoteConfigParameter,omitempty" xml:"RemoteConfigParameter,omitempty"`
	// The type of resource to query. For example, set the value to oss_regions to query OSS regions, oss_buckets to query OSS buckets, kafka_topics to query Kafka topics, or s3_buckets to query Amazon S3 buckets.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss_buckets
	RemoteConfigType *string `json:"RemoteConfigType,omitempty" xml:"RemoteConfigType,omitempty"`
	// The UID of the member account specified when the administrator switches to the member account view.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s GetRemoteConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRemoteConfigRequest) GoString() string {
	return s.String()
}

func (s *GetRemoteConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *GetRemoteConfigRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetRemoteConfigRequest) GetRemoteConfigParameter() *string {
	return s.RemoteConfigParameter
}

func (s *GetRemoteConfigRequest) GetRemoteConfigType() *string {
	return s.RemoteConfigType
}

func (s *GetRemoteConfigRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *GetRemoteConfigRequest) SetLang(v string) *GetRemoteConfigRequest {
	s.Lang = &v
	return s
}

func (s *GetRemoteConfigRequest) SetRegionId(v string) *GetRemoteConfigRequest {
	s.RegionId = &v
	return s
}

func (s *GetRemoteConfigRequest) SetRemoteConfigParameter(v string) *GetRemoteConfigRequest {
	s.RemoteConfigParameter = &v
	return s
}

func (s *GetRemoteConfigRequest) SetRemoteConfigType(v string) *GetRemoteConfigRequest {
	s.RemoteConfigType = &v
	return s
}

func (s *GetRemoteConfigRequest) SetRoleFor(v int64) *GetRemoteConfigRequest {
	s.RoleFor = &v
	return s
}

func (s *GetRemoteConfigRequest) Validate() error {
	return dara.Validate(s)
}
