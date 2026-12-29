// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPostCustomizeRuleTestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *PostCustomizeRuleTestRequest
	GetId() *int64
	SetRegionId(v string) *PostCustomizeRuleTestRequest
	GetRegionId() *string
	SetRoleFor(v int64) *PostCustomizeRuleTestRequest
	GetRoleFor() *int64
	SetRoleType(v int32) *PostCustomizeRuleTestRequest
	GetRoleType() *int32
	SetSimulatedData(v string) *PostCustomizeRuleTestRequest
	GetSimulatedData() *string
	SetTestType(v string) *PostCustomizeRuleTestRequest
	GetTestType() *string
}

type PostCustomizeRuleTestRequest struct {
	// The ID of the custom rule.
	//
	// example:
	//
	// 123456789
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The region of the data management center for Threat Analysis. Select the region based on the region of your assets. Valid values:
	//
	// - cn-hangzhou: Assets are in the Chinese mainland and Hong Kong (China).
	//
	// - ap-southeast-1: Assets are outside the Chinese mainland.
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
	// - 0: Current Alibaba Cloud account view.
	//
	// - 1: All accounts in the enterprise view.
	//
	// example:
	//
	// 1
	RoleType *int32 `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The simulated test data. Specify this parameter only when the test type is simulate.
	//
	// example:
	//
	// [{"key1":"value1","key2":"value2","key3":"value3","key4":"value4","key5":"value5"}]
	SimulatedData *string `json:"SimulatedData,omitempty" xml:"SimulatedData,omitempty"`
	// The test type. Valid values:
	//
	// - simulate: Impersonation data test.
	//
	// - business: Business data test.
	//
	// example:
	//
	// simulate
	TestType *string `json:"TestType,omitempty" xml:"TestType,omitempty"`
}

func (s PostCustomizeRuleTestRequest) String() string {
	return dara.Prettify(s)
}

func (s PostCustomizeRuleTestRequest) GoString() string {
	return s.String()
}

func (s *PostCustomizeRuleTestRequest) GetId() *int64 {
	return s.Id
}

func (s *PostCustomizeRuleTestRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *PostCustomizeRuleTestRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *PostCustomizeRuleTestRequest) GetRoleType() *int32 {
	return s.RoleType
}

func (s *PostCustomizeRuleTestRequest) GetSimulatedData() *string {
	return s.SimulatedData
}

func (s *PostCustomizeRuleTestRequest) GetTestType() *string {
	return s.TestType
}

func (s *PostCustomizeRuleTestRequest) SetId(v int64) *PostCustomizeRuleTestRequest {
	s.Id = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) SetRegionId(v string) *PostCustomizeRuleTestRequest {
	s.RegionId = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) SetRoleFor(v int64) *PostCustomizeRuleTestRequest {
	s.RoleFor = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) SetRoleType(v int32) *PostCustomizeRuleTestRequest {
	s.RoleType = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) SetSimulatedData(v string) *PostCustomizeRuleTestRequest {
	s.SimulatedData = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) SetTestType(v string) *PostCustomizeRuleTestRequest {
	s.TestType = &v
	return s
}

func (s *PostCustomizeRuleTestRequest) Validate() error {
	return dara.Validate(s)
}
