// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateDerivedIndexesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchCreateDerivedIndexesResponseBody
	GetCode() *string
	SetData(v *BatchCreateDerivedIndexesResponseBodyData) *BatchCreateDerivedIndexesResponseBody
	GetData() *BatchCreateDerivedIndexesResponseBodyData
	SetHttpStatusCode(v int32) *BatchCreateDerivedIndexesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BatchCreateDerivedIndexesResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchCreateDerivedIndexesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchCreateDerivedIndexesResponseBody
	GetSuccess() *bool
}

type BatchCreateDerivedIndexesResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The mapping between the created derived metrics and their corresponding aggregate tables.
	Data *BatchCreateDerivedIndexesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. It cannot be used as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BatchCreateDerivedIndexesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchCreateDerivedIndexesResponseBody) GetData() *BatchCreateDerivedIndexesResponseBodyData {
	return s.Data
}

func (s *BatchCreateDerivedIndexesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BatchCreateDerivedIndexesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchCreateDerivedIndexesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchCreateDerivedIndexesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchCreateDerivedIndexesResponseBody) SetCode(v string) *BatchCreateDerivedIndexesResponseBody {
	s.Code = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) SetData(v *BatchCreateDerivedIndexesResponseBodyData) *BatchCreateDerivedIndexesResponseBody {
	s.Data = v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) SetHttpStatusCode(v int32) *BatchCreateDerivedIndexesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) SetMessage(v string) *BatchCreateDerivedIndexesResponseBody {
	s.Message = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) SetRequestId(v string) *BatchCreateDerivedIndexesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) SetSuccess(v bool) *BatchCreateDerivedIndexesResponseBody {
	s.Success = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchCreateDerivedIndexesResponseBodyData struct {
	// The items. The order corresponds one-to-one with Command.Items, matching by the same index starting from the first element.
	Items []*BatchCreateDerivedIndexesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
}

func (s BatchCreateDerivedIndexesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesResponseBodyData) GetItems() []*BatchCreateDerivedIndexesResponseBodyDataItems {
	return s.Items
}

func (s *BatchCreateDerivedIndexesResponseBodyData) SetItems(v []*BatchCreateDerivedIndexesResponseBodyDataItems) *BatchCreateDerivedIndexesResponseBodyData {
	s.Items = v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchCreateDerivedIndexesResponseBodyDataItems struct {
	// The ID of the newly created derived metric for this item. It can be used individually for UpdateDerivedIndex, or aggregated into DerivedIndexIdList to call SubmitDerivedIndex.
	//
	// example:
	//
	// 223556
	DerivedIndexId *int64 `json:"DerivedIndexId,omitempty" xml:"DerivedIndexId,omitempty"`
	// The ID of the aggregate table to which this item belongs. Multiple items may share the same aggregate table. Pass this value to the ModelId parameter of GetSummaryTable. Do not put it into DerivedIndexIdList.
	//
	// example:
	//
	// 223553
	DomainSummaryId *int64 `json:"DomainSummaryId,omitempty" xml:"DomainSummaryId,omitempty"`
}

func (s BatchCreateDerivedIndexesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesResponseBodyDataItems) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *BatchCreateDerivedIndexesResponseBodyDataItems) GetDomainSummaryId() *int64 {
	return s.DomainSummaryId
}

func (s *BatchCreateDerivedIndexesResponseBodyDataItems) SetDerivedIndexId(v int64) *BatchCreateDerivedIndexesResponseBodyDataItems {
	s.DerivedIndexId = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBodyDataItems) SetDomainSummaryId(v int64) *BatchCreateDerivedIndexesResponseBodyDataItems {
	s.DomainSummaryId = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
