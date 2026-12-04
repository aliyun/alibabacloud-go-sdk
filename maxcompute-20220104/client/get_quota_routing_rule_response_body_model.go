// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaRoutingRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetQuotaRoutingRuleResponseBodyData) *GetQuotaRoutingRuleResponseBody
	GetData() *GetQuotaRoutingRuleResponseBodyData
	SetRequestId(v string) *GetQuotaRoutingRuleResponseBody
	GetRequestId() *string
}

type GetQuotaRoutingRuleResponseBody struct {
	// The configuration of the specified routing rule.
	Data *GetQuotaRoutingRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetQuotaRoutingRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaRoutingRuleResponseBody) GoString() string {
	return s.String()
}

func (s *GetQuotaRoutingRuleResponseBody) GetData() *GetQuotaRoutingRuleResponseBodyData {
	return s.Data
}

func (s *GetQuotaRoutingRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetQuotaRoutingRuleResponseBody) SetData(v *GetQuotaRoutingRuleResponseBodyData) *GetQuotaRoutingRuleResponseBody {
	s.Data = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBody) SetRequestId(v string) *GetQuotaRoutingRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetQuotaRoutingRuleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaRoutingRuleResponseBodyData struct {
	// The routing mode of the rule. The example indicates the exclusive mode.
	//
	// example:
	//
	// EXCLUSIVE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The name of the routing rule.
	//
	// example:
	//
	// example_route_rule
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The matched job priority range.
	PriorityRange []*int32 `json:"priorityRange,omitempty" xml:"priorityRange,omitempty" type:"Repeated"`
	// The list of matched product IDs.
	ProductIdList []*string `json:"productIdList,omitempty" xml:"productIdList,omitempty" type:"Repeated"`
	// The list of matched project names.
	ProjectList []*string `json:"projectList,omitempty" xml:"projectList,omitempty" type:"Repeated"`
	// The additional settings of the rule, returned as key-value pairs.
	//
	// example:
	//
	// {"odps.sql.type.system.odps2":"true"}
	Settings map[string]*string `json:"settings,omitempty" xml:"settings,omitempty"`
	// The list of matched job types.
	TypeList []*string `json:"typeList,omitempty" xml:"typeList,omitempty" type:"Repeated"`
	// The list of matched user identifiers.
	UserList []*string `json:"userList,omitempty" xml:"userList,omitempty" type:"Repeated"`
}

func (s GetQuotaRoutingRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaRoutingRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetMode() *string {
	return s.Mode
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetPriorityRange() []*int32 {
	return s.PriorityRange
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetProductIdList() []*string {
	return s.ProductIdList
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetProjectList() []*string {
	return s.ProjectList
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetSettings() map[string]*string {
	return s.Settings
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetTypeList() []*string {
	return s.TypeList
}

func (s *GetQuotaRoutingRuleResponseBodyData) GetUserList() []*string {
	return s.UserList
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetMode(v string) *GetQuotaRoutingRuleResponseBodyData {
	s.Mode = &v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetName(v string) *GetQuotaRoutingRuleResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetPriorityRange(v []*int32) *GetQuotaRoutingRuleResponseBodyData {
	s.PriorityRange = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetProductIdList(v []*string) *GetQuotaRoutingRuleResponseBodyData {
	s.ProductIdList = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetProjectList(v []*string) *GetQuotaRoutingRuleResponseBodyData {
	s.ProjectList = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetSettings(v map[string]*string) *GetQuotaRoutingRuleResponseBodyData {
	s.Settings = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetTypeList(v []*string) *GetQuotaRoutingRuleResponseBodyData {
	s.TypeList = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) SetUserList(v []*string) *GetQuotaRoutingRuleResponseBodyData {
	s.UserList = v
	return s
}

func (s *GetQuotaRoutingRuleResponseBodyData) Validate() error {
	return dara.Validate(s)
}
