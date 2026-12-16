// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeModelClassListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClassCode(v string) *DescribeModelClassListRequest
	GetClassCode() *string
	SetModelName(v string) *DescribeModelClassListRequest
	GetModelName() *string
	SetModelType(v string) *DescribeModelClassListRequest
	GetModelType() *string
	SetRegionId(v string) *DescribeModelClassListRequest
	GetRegionId() *string
	SetRelatedDBType(v string) *DescribeModelClassListRequest
	GetRelatedDBType() *string
}

type DescribeModelClassListRequest struct {
	// The specification code used for exact filtering. The filtered results represent the intersection of the associated database family and the model support scope.
	//
	// example:
	//
	// polar.ai.g8.2xlarge
	ClassCode *string `json:"ClassCode,omitempty" xml:"ClassCode,omitempty"`
	// The name of the model asset. For public models, use the platform model name. For custom models, use CustomModelName.
	//
	// example:
	//
	// Qwen3-32B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model type. Valid values: public and custom. If this parameter is not empty, ModelName must also be provided.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The associated database type. Valid values: mysql and pg. If this parameter is not provided or is left empty, the default value is pg. This parameter is independent of the inference engine.
	//
	// example:
	//
	// mysql
	RelatedDBType *string `json:"RelatedDBType,omitempty" xml:"RelatedDBType,omitempty"`
}

func (s DescribeModelClassListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeModelClassListRequest) GoString() string {
	return s.String()
}

func (s *DescribeModelClassListRequest) GetClassCode() *string {
	return s.ClassCode
}

func (s *DescribeModelClassListRequest) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeModelClassListRequest) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeModelClassListRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeModelClassListRequest) GetRelatedDBType() *string {
	return s.RelatedDBType
}

func (s *DescribeModelClassListRequest) SetClassCode(v string) *DescribeModelClassListRequest {
	s.ClassCode = &v
	return s
}

func (s *DescribeModelClassListRequest) SetModelName(v string) *DescribeModelClassListRequest {
	s.ModelName = &v
	return s
}

func (s *DescribeModelClassListRequest) SetModelType(v string) *DescribeModelClassListRequest {
	s.ModelType = &v
	return s
}

func (s *DescribeModelClassListRequest) SetRegionId(v string) *DescribeModelClassListRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeModelClassListRequest) SetRelatedDBType(v string) *DescribeModelClassListRequest {
	s.RelatedDBType = &v
	return s
}

func (s *DescribeModelClassListRequest) Validate() error {
	return dara.Validate(s)
}
