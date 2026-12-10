// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIDBClusterAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeAIDBClusterAttributeRequest
	GetDBClusterId() *string
	SetModelSpaceName(v string) *DescribeAIDBClusterAttributeRequest
	GetModelSpaceName() *string
	SetOwnerAccount(v string) *DescribeAIDBClusterAttributeRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeAIDBClusterAttributeRequest
	GetOwnerId() *int64
	SetPageNumber(v int32) *DescribeAIDBClusterAttributeRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeAIDBClusterAttributeRequest
	GetPageSize() *int32
	SetResourceOwnerAccount(v string) *DescribeAIDBClusterAttributeRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeAIDBClusterAttributeRequest
	GetResourceOwnerId() *int64
}

type DescribeAIDBClusterAttributeRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-****************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The ID of the space to which the model belongs. This value is the same as DBClusterId when you query the overall view of the space. Passing only this parameter does not change a single-model query to a space view.
	//
	// example:
	//
	// pms-example
	ModelSpaceName *string `json:"ModelSpaceName,omitempty" xml:"ModelSpaceName,omitempty"`
	OwnerAccount   *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId        *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The page number for the single-model node topology. If omitted, the value is determined by the downstream service.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for the single-model node topology. The pagination rules are determined by the downstream service.
	//
	// example:
	//
	// 20
	PageSize             *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s DescribeAIDBClusterAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIDBClusterAttributeRequest) GoString() string {
	return s.String()
}

func (s *DescribeAIDBClusterAttributeRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeAIDBClusterAttributeRequest) GetModelSpaceName() *string {
	return s.ModelSpaceName
}

func (s *DescribeAIDBClusterAttributeRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeAIDBClusterAttributeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeAIDBClusterAttributeRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeAIDBClusterAttributeRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAIDBClusterAttributeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeAIDBClusterAttributeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeAIDBClusterAttributeRequest) SetDBClusterId(v string) *DescribeAIDBClusterAttributeRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetModelSpaceName(v string) *DescribeAIDBClusterAttributeRequest {
	s.ModelSpaceName = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetOwnerAccount(v string) *DescribeAIDBClusterAttributeRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetOwnerId(v int64) *DescribeAIDBClusterAttributeRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetPageNumber(v int32) *DescribeAIDBClusterAttributeRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetPageSize(v int32) *DescribeAIDBClusterAttributeRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetResourceOwnerAccount(v string) *DescribeAIDBClusterAttributeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) SetResourceOwnerId(v int64) *DescribeAIDBClusterAttributeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeAIDBClusterAttributeRequest) Validate() error {
	return dara.Validate(s)
}
