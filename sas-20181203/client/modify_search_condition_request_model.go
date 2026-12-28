// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySearchConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterConditions(v string) *ModifySearchConditionRequest
	GetFilterConditions() *string
	SetName(v string) *ModifySearchConditionRequest
	GetName() *string
	SetResourceDirectoryAccountId(v int64) *ModifySearchConditionRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ModifySearchConditionRequest
	GetSourceIp() *string
	SetType(v string) *ModifySearchConditionRequest
	GetType() *string
}

type ModifySearchConditionRequest struct {
	// The filter conditions. This parameter is in JSON format. Pay attention to the case sensitivity when you specify this parameter. This parameter contains the following fields:
	//
	// - **filterParams**: the filter parameters. This parameter is in JSON format and contains the following fields:
	//
	//   - **label**: the display name for search in the console.
	//
	//   - **value**: the filter parameter conditions. This parameter is in JSON format and contains the following fields:
	//
	//      - **name**: the field of the filter condition. For more information about the valid values of this field, see the description.
	//
	//      - **value**: the value of the filter condition field.
	//
	// - **LogicalExp**: the logical relationship between multiple filter conditions. Valid values:
	//
	//   - **OR**: OR
	//
	//   - **AND**: AND
	//
	// > Valid values of **name**:
	//
	// > - If **Type*	- is set to **ecs**, you can call the [DescribeCriteria](~~DescribeCriteria~~) operation to query the supported search conditions.
	//
	// > - If **Type*	- is set to **cloud_product**, you can call the [GetCloudAssetCriteria](~~GetCloudAssetCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// {
	//
	//     "filterParams": [
	//
	//         {
	//
	//             "label": "UUID：xxx",
	//
	//             "value": "{\"name\":\"uuidList\",\"value\":\"xxx\"}"
	//
	//         }
	//
	//     ],
	//
	//     "LogicalExp": "OR"
	//
	// }
	FilterConditions *string `json:"FilterConditions,omitempty" xml:"FilterConditions,omitempty"`
	// The name of the common filter condition.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter because the system automatically obtains it.
	//
	// example:
	//
	// 27.223.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The asset type. Default value: **ecs**. Valid values:
	//
	// - **ecs**: server assets
	//
	// - **cloud_product**: cloud services
	//
	// example:
	//
	// ecs
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifySearchConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySearchConditionRequest) GoString() string {
	return s.String()
}

func (s *ModifySearchConditionRequest) GetFilterConditions() *string {
	return s.FilterConditions
}

func (s *ModifySearchConditionRequest) GetName() *string {
	return s.Name
}

func (s *ModifySearchConditionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifySearchConditionRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifySearchConditionRequest) GetType() *string {
	return s.Type
}

func (s *ModifySearchConditionRequest) SetFilterConditions(v string) *ModifySearchConditionRequest {
	s.FilterConditions = &v
	return s
}

func (s *ModifySearchConditionRequest) SetName(v string) *ModifySearchConditionRequest {
	s.Name = &v
	return s
}

func (s *ModifySearchConditionRequest) SetResourceDirectoryAccountId(v int64) *ModifySearchConditionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifySearchConditionRequest) SetSourceIp(v string) *ModifySearchConditionRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifySearchConditionRequest) SetType(v string) *ModifySearchConditionRequest {
	s.Type = &v
	return s
}

func (s *ModifySearchConditionRequest) Validate() error {
	return dara.Validate(s)
}
