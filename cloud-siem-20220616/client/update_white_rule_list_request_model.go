// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWhiteRuleListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpression(v string) *UpdateWhiteRuleListRequest
	GetExpression() *string
	SetIncidentUuid(v string) *UpdateWhiteRuleListRequest
	GetIncidentUuid() *string
	SetRegionId(v string) *UpdateWhiteRuleListRequest
	GetRegionId() *string
	SetRoleFor(v int64) *UpdateWhiteRuleListRequest
	GetRoleFor() *int64
	SetRoleType(v int32) *UpdateWhiteRuleListRequest
	GetRoleType() *int32
	SetWhiteRuleId(v int64) *UpdateWhiteRuleListRequest
	GetWhiteRuleId() *int64
}

type UpdateWhiteRuleListRequest struct {
	// The alert whitelist rule. Encode the following content as a JSON string.
	//
	// - To update an existing rule, set WhiteRuleId to the ID of the existing rule and set Expression to a single expression object. You can use the Expression object returned by DescribeWhiteRuleList and retain the capitalization of fields such as Logic and Conditions.
	//
	// - To create a rule, set WhiteRuleId to 0 and set Expression to an array of rule objects. The expression field of each rule object contains an expression object.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Logic":"1","Conditions":[{"ItemId":1,"Operator":"=","IsNot":false,"Left":{"Value":"ip","IsVar":true},"Right":{"Value":"192.0.2.1","IsVar":false,"Type":"String"}}]}
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// The globally unique ID of the incident.
	//
	// example:
	//
	// 85ea4241-798f-4684-a876-65d4f0c3****
	IncidentUuid *string `json:"IncidentUuid,omitempty" xml:"IncidentUuid,omitempty"`
	// The region where the data management center for Threat Analysis is located. Select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: Assets are located in the Chinese mainland and Hong Kong (China).
	//
	// - ap-southeast-1: Assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator switches to.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The view type. Valid values:
	//
	// - 0: The view of the current Alibaba Cloud account.
	//
	// - 1: The view of all accounts in the enterprise.
	//
	// example:
	//
	// 1
	RoleType *int32 `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The unique ID of the whitelist rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456789
	WhiteRuleId *int64 `json:"WhiteRuleId,omitempty" xml:"WhiteRuleId,omitempty"`
}

func (s UpdateWhiteRuleListRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWhiteRuleListRequest) GoString() string {
	return s.String()
}

func (s *UpdateWhiteRuleListRequest) GetExpression() *string {
	return s.Expression
}

func (s *UpdateWhiteRuleListRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *UpdateWhiteRuleListRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateWhiteRuleListRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *UpdateWhiteRuleListRequest) GetRoleType() *int32 {
	return s.RoleType
}

func (s *UpdateWhiteRuleListRequest) GetWhiteRuleId() *int64 {
	return s.WhiteRuleId
}

func (s *UpdateWhiteRuleListRequest) SetExpression(v string) *UpdateWhiteRuleListRequest {
	s.Expression = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) SetIncidentUuid(v string) *UpdateWhiteRuleListRequest {
	s.IncidentUuid = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) SetRegionId(v string) *UpdateWhiteRuleListRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) SetRoleFor(v int64) *UpdateWhiteRuleListRequest {
	s.RoleFor = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) SetRoleType(v int32) *UpdateWhiteRuleListRequest {
	s.RoleType = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) SetWhiteRuleId(v int64) *UpdateWhiteRuleListRequest {
	s.WhiteRuleId = &v
	return s
}

func (s *UpdateWhiteRuleListRequest) Validate() error {
	return dara.Validate(s)
}
