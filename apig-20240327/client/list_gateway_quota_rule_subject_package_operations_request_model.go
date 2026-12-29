// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGatewayQuotaRuleSubjectPackageOperationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsRequest
	GetPageSize() *int32
}

type ListGatewayQuotaRuleSubjectPackageOperationsRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 500. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsRequest) GoString() string {
	return s.String()
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsRequest) SetPageNumber(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsRequest) SetPageSize(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsRequest) Validate() error {
	return dara.Validate(s)
}
