// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateListShrinkRequest
	GetDescription() *string
	SetId(v int64) *UpdateListShrinkRequest
	GetId() *int64
	SetItemsShrink(v string) *UpdateListShrinkRequest
	GetItemsShrink() *string
	SetName(v string) *UpdateListShrinkRequest
	GetName() *string
}

type UpdateListShrinkRequest struct {
	// The updated description of the list.
	//
	// This parameter is required.
	//
	// example:
	//
	// a custom list
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the custom list. You can obtain the ID by calling the [ListLists](https://help.aliyun.com/document_detail/2850217.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 40000001
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The updated items in the list. The value is a JSON array string, such as `["1.1.1.1","2.2.2.2"]`.
	//
	// **Full overwrite semantics**: The specified Items completely overwrite the existing list items instead of being appended to them.
	//
	// > ⚠️ **If you do not specify this parameter or specify an empty value, the existing list items are cleared**. To retain the existing items and append new ones, call the GetList operation to retrieve the existing Items, concatenate the new items, and then submit them all at once.
	//
	// **Item format**: The format depends on the Kind specified when the list was created. The UpdateList operation does not support modifying the Kind.
	//
	// - If Kind is set to ip: Each item must be a valid IP address or CIDR block. If an item is invalid, the WrongValueMatched error is returned.
	//
	// - For other Kind values: The item format follows the specified conventions. The number of items is limited by the tenant quota NumberItemsPerList. This limit does not apply to the ip kind.
	//
	// This parameter is required.
	//
	// example:
	//
	// a custom list
	ItemsShrink *string `json:"Items,omitempty" xml:"Items,omitempty"`
	// The updated name of the custom list. This parameter is required if you want to update the name. If you do not specify this parameter, the original name is retained.
	//
	// **Naming rules**: The name can contain only letters, digits, and underscores (`^\w{1,64}$`) and must be 1 to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s UpdateListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateListShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateListShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateListShrinkRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateListShrinkRequest) GetItemsShrink() *string {
	return s.ItemsShrink
}

func (s *UpdateListShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateListShrinkRequest) SetDescription(v string) *UpdateListShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateListShrinkRequest) SetId(v int64) *UpdateListShrinkRequest {
	s.Id = &v
	return s
}

func (s *UpdateListShrinkRequest) SetItemsShrink(v string) *UpdateListShrinkRequest {
	s.ItemsShrink = &v
	return s
}

func (s *UpdateListShrinkRequest) SetName(v string) *UpdateListShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
