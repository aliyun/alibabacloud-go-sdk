// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListQuotaRoutingRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPathType(v string) *ListQuotaRoutingRulesRequest
	GetPathType() *string
	SetQuotaPath(v string) *ListQuotaRoutingRulesRequest
	GetQuotaPath() *string
}

type ListQuotaRoutingRulesRequest struct {
	// The quota path type. Only nickname is supported. Default value: nickname.
	//
	// example:
	//
	// nickname
	PathType *string `json:"pathType,omitempty" xml:"pathType,omitempty"`
	// The name path of the sub-quota, which consists of the parent quota name and the sub-quota name connected by a number sign.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_quota#example_subquota
	QuotaPath *string `json:"quotaPath,omitempty" xml:"quotaPath,omitempty"`
}

func (s ListQuotaRoutingRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListQuotaRoutingRulesRequest) GoString() string {
	return s.String()
}

func (s *ListQuotaRoutingRulesRequest) GetPathType() *string {
	return s.PathType
}

func (s *ListQuotaRoutingRulesRequest) GetQuotaPath() *string {
	return s.QuotaPath
}

func (s *ListQuotaRoutingRulesRequest) SetPathType(v string) *ListQuotaRoutingRulesRequest {
	s.PathType = &v
	return s
}

func (s *ListQuotaRoutingRulesRequest) SetQuotaPath(v string) *ListQuotaRoutingRulesRequest {
	s.QuotaPath = &v
	return s
}

func (s *ListQuotaRoutingRulesRequest) Validate() error {
	return dara.Validate(s)
}
