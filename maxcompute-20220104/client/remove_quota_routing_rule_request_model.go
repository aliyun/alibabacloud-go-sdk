// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveQuotaRoutingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPathType(v string) *RemoveQuotaRoutingRuleRequest
	GetPathType() *string
	SetQuotaPath(v string) *RemoveQuotaRoutingRuleRequest
	GetQuotaPath() *string
}

type RemoveQuotaRoutingRuleRequest struct {
	// The quota path type. Only nickname is supported. If omitted, the default value is nickname.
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

func (s RemoveQuotaRoutingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveQuotaRoutingRuleRequest) GoString() string {
	return s.String()
}

func (s *RemoveQuotaRoutingRuleRequest) GetPathType() *string {
	return s.PathType
}

func (s *RemoveQuotaRoutingRuleRequest) GetQuotaPath() *string {
	return s.QuotaPath
}

func (s *RemoveQuotaRoutingRuleRequest) SetPathType(v string) *RemoveQuotaRoutingRuleRequest {
	s.PathType = &v
	return s
}

func (s *RemoveQuotaRoutingRuleRequest) SetQuotaPath(v string) *RemoveQuotaRoutingRuleRequest {
	s.QuotaPath = &v
	return s
}

func (s *RemoveQuotaRoutingRuleRequest) Validate() error {
	return dara.Validate(s)
}
