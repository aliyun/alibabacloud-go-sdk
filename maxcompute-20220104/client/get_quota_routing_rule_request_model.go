// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaRoutingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPathType(v string) *GetQuotaRoutingRuleRequest
	GetPathType() *string
	SetQuotaPath(v string) *GetQuotaRoutingRuleRequest
	GetQuotaPath() *string
}

type GetQuotaRoutingRuleRequest struct {
	// The quota path type. Only nickname is supported. If omitted, the default value nickname is used.
	//
	// example:
	//
	// nickname
	PathType *string `json:"pathType,omitempty" xml:"pathType,omitempty"`
	// The name path of the sub-quota, which consists of the parent quota name and the sub-quota name joined by a number sign.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_quota#example_subquota
	QuotaPath *string `json:"quotaPath,omitempty" xml:"quotaPath,omitempty"`
}

func (s GetQuotaRoutingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaRoutingRuleRequest) GoString() string {
	return s.String()
}

func (s *GetQuotaRoutingRuleRequest) GetPathType() *string {
	return s.PathType
}

func (s *GetQuotaRoutingRuleRequest) GetQuotaPath() *string {
	return s.QuotaPath
}

func (s *GetQuotaRoutingRuleRequest) SetPathType(v string) *GetQuotaRoutingRuleRequest {
	s.PathType = &v
	return s
}

func (s *GetQuotaRoutingRuleRequest) SetQuotaPath(v string) *GetQuotaRoutingRuleRequest {
	s.QuotaPath = &v
	return s
}

func (s *GetQuotaRoutingRuleRequest) Validate() error {
	return dara.Validate(s)
}
