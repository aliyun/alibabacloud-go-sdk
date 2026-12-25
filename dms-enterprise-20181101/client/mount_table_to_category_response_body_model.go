// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMountTableToCategoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *MountTableToCategoryResponseBodyData) *MountTableToCategoryResponseBody
	GetData() *MountTableToCategoryResponseBodyData
	SetErrorCode(v string) *MountTableToCategoryResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *MountTableToCategoryResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *MountTableToCategoryResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *MountTableToCategoryResponseBody
	GetSuccess() *bool
}

type MountTableToCategoryResponseBody struct {
	// The mount result.
	Data *MountTableToCategoryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s MountTableToCategoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MountTableToCategoryResponseBody) GoString() string {
	return s.String()
}

func (s *MountTableToCategoryResponseBody) GetData() *MountTableToCategoryResponseBodyData {
	return s.Data
}

func (s *MountTableToCategoryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *MountTableToCategoryResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *MountTableToCategoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MountTableToCategoryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *MountTableToCategoryResponseBody) SetData(v *MountTableToCategoryResponseBodyData) *MountTableToCategoryResponseBody {
	s.Data = v
	return s
}

func (s *MountTableToCategoryResponseBody) SetErrorCode(v string) *MountTableToCategoryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *MountTableToCategoryResponseBody) SetErrorMessage(v string) *MountTableToCategoryResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *MountTableToCategoryResponseBody) SetRequestId(v string) *MountTableToCategoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *MountTableToCategoryResponseBody) SetSuccess(v bool) *MountTableToCategoryResponseBody {
	s.Success = &v
	return s
}

func (s *MountTableToCategoryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MountTableToCategoryResponseBodyData struct {
	// The ID of the category to which the table is finally mounted. This parameter is empty if the table is only unmounted and no category parameters are specified.
	//
	// example:
	//
	// FC-0F46B2A2E4FA22AF
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// Indicates whether a new mount relationship is created. A value of false indicates that the relationship between the table and the target category already exists.
	NewlyMounted *bool `json:"NewlyMounted,omitempty" xml:"NewlyMounted,omitempty"`
	// The IDs of the original categories from which the table is unmounted in this request. Under single-mount semantics, mounting the table to a new category automatically unmounts it from the old categories.
	RemovedCategoryIds []*int64 `json:"RemovedCategoryIds,omitempty" xml:"RemovedCategoryIds,omitempty" type:"Repeated"`
	// The table ID.
	//
	// example:
	//
	// 1760934XXX
	TableId *int64 `json:"TableId,omitempty" xml:"TableId,omitempty"`
}

func (s MountTableToCategoryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s MountTableToCategoryResponseBodyData) GoString() string {
	return s.String()
}

func (s *MountTableToCategoryResponseBodyData) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *MountTableToCategoryResponseBodyData) GetNewlyMounted() *bool {
	return s.NewlyMounted
}

func (s *MountTableToCategoryResponseBodyData) GetRemovedCategoryIds() []*int64 {
	return s.RemovedCategoryIds
}

func (s *MountTableToCategoryResponseBodyData) GetTableId() *int64 {
	return s.TableId
}

func (s *MountTableToCategoryResponseBodyData) SetCategoryId(v int64) *MountTableToCategoryResponseBodyData {
	s.CategoryId = &v
	return s
}

func (s *MountTableToCategoryResponseBodyData) SetNewlyMounted(v bool) *MountTableToCategoryResponseBodyData {
	s.NewlyMounted = &v
	return s
}

func (s *MountTableToCategoryResponseBodyData) SetRemovedCategoryIds(v []*int64) *MountTableToCategoryResponseBodyData {
	s.RemovedCategoryIds = v
	return s
}

func (s *MountTableToCategoryResponseBodyData) SetTableId(v int64) *MountTableToCategoryResponseBodyData {
	s.TableId = &v
	return s
}

func (s *MountTableToCategoryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
