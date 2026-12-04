// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateQuotaRoutingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateQuotaRoutingRuleRequest
	GetBody() *string
	SetPathType(v string) *UpdateQuotaRoutingRuleRequest
	GetPathType() *string
	SetQuotaPath(v string) *UpdateQuotaRoutingRuleRequest
	GetQuotaPath() *string
}

type UpdateQuotaRoutingRuleRequest struct {
	// The updated JSON configuration for the routing rule. You can specify a new rule name, routing mode, and matching conditions.
	//
	// example:
	//
	// {"name":"example_route_rule","mode":"EXCLUSIVE","projectList":["example_project"],"typeList":["SQL"]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The quota path type. Only nickname is supported. If this parameter is omitted, nickname is used by default.
	//
	// example:
	//
	// nickname
	PathType *string `json:"pathType,omitempty" xml:"pathType,omitempty"`
	// The name path of the sub-quota, which consists of the parent quota name and the sub-quota name separated by a number sign.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_quota#example_subquota
	QuotaPath *string `json:"quotaPath,omitempty" xml:"quotaPath,omitempty"`
}

func (s UpdateQuotaRoutingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateQuotaRoutingRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateQuotaRoutingRuleRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateQuotaRoutingRuleRequest) GetPathType() *string {
	return s.PathType
}

func (s *UpdateQuotaRoutingRuleRequest) GetQuotaPath() *string {
	return s.QuotaPath
}

func (s *UpdateQuotaRoutingRuleRequest) SetBody(v string) *UpdateQuotaRoutingRuleRequest {
	s.Body = &v
	return s
}

func (s *UpdateQuotaRoutingRuleRequest) SetPathType(v string) *UpdateQuotaRoutingRuleRequest {
	s.PathType = &v
	return s
}

func (s *UpdateQuotaRoutingRuleRequest) SetQuotaPath(v string) *UpdateQuotaRoutingRuleRequest {
	s.QuotaPath = &v
	return s
}

func (s *UpdateQuotaRoutingRuleRequest) Validate() error {
	return dara.Validate(s)
}
