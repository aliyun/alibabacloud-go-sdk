// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateQuotaRoutingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *CreateQuotaRoutingRuleRequest
	GetBody() *string
	SetPathType(v string) *CreateQuotaRoutingRuleRequest
	GetPathType() *string
	SetQuotaPath(v string) *CreateQuotaRoutingRuleRequest
	GetQuotaPath() *string
}

type CreateQuotaRoutingRuleRequest struct {
	// The JSON configuration of the routing rule. It includes the rule name and routing mode, and allows you to specify matching items or job types.
	//
	// example:
	//
	// {"name":"example_route_rule","mode":"EXCLUSIVE","projectList":["example_project"],"typeList":["SQL"]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The quota path type. Only nickname is supported. If omitted, the default value is nickname.
	//
	// example:
	//
	// nickname
	PathType *string `json:"pathType,omitempty" xml:"pathType,omitempty"`
	// The name path of the sub-quota, which consists of the parent quota name and the sub-quota name joined by a hash.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_quota#example_subquota
	QuotaPath *string `json:"quotaPath,omitempty" xml:"quotaPath,omitempty"`
}

func (s CreateQuotaRoutingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateQuotaRoutingRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateQuotaRoutingRuleRequest) GetBody() *string {
	return s.Body
}

func (s *CreateQuotaRoutingRuleRequest) GetPathType() *string {
	return s.PathType
}

func (s *CreateQuotaRoutingRuleRequest) GetQuotaPath() *string {
	return s.QuotaPath
}

func (s *CreateQuotaRoutingRuleRequest) SetBody(v string) *CreateQuotaRoutingRuleRequest {
	s.Body = &v
	return s
}

func (s *CreateQuotaRoutingRuleRequest) SetPathType(v string) *CreateQuotaRoutingRuleRequest {
	s.PathType = &v
	return s
}

func (s *CreateQuotaRoutingRuleRequest) SetQuotaPath(v string) *CreateQuotaRoutingRuleRequest {
	s.QuotaPath = &v
	return s
}

func (s *CreateQuotaRoutingRuleRequest) Validate() error {
	return dara.Validate(s)
}
