// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetHomoAtomicIndexResponseBody
	GetCode() *string
	SetData(v *GetHomoAtomicIndexResponseBodyData) *GetHomoAtomicIndexResponseBody
	GetData() *GetHomoAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *GetHomoAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetHomoAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetHomoAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetHomoAtomicIndexResponseBody
	GetSuccess() *bool
}

type GetHomoAtomicIndexResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The query result of homologous atomic metrics.
	Data *GetHomoAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetHomoAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetHomoAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *GetHomoAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetHomoAtomicIndexResponseBody) GetData() *GetHomoAtomicIndexResponseBodyData {
	return s.Data
}

func (s *GetHomoAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetHomoAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetHomoAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetHomoAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetHomoAtomicIndexResponseBody) SetCode(v string) *GetHomoAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) SetData(v *GetHomoAtomicIndexResponseBodyData) *GetHomoAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) SetHttpStatusCode(v int32) *GetHomoAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) SetMessage(v string) *GetHomoAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) SetRequestId(v string) *GetHomoAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) SetSuccess(v bool) *GetHomoAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHomoAtomicIndexResponseBodyData struct {
	// The groups of homologous atomic metrics divided by source logical tables.
	DerivedAtomicIndexGroups []*GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups `json:"DerivedAtomicIndexGroups,omitempty" xml:"DerivedAtomicIndexGroups,omitempty" type:"Repeated"`
}

func (s GetHomoAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetHomoAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetHomoAtomicIndexResponseBodyData) GetDerivedAtomicIndexGroups() []*GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups {
	return s.DerivedAtomicIndexGroups
}

func (s *GetHomoAtomicIndexResponseBodyData) SetDerivedAtomicIndexGroups(v []*GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) *GetHomoAtomicIndexResponseBodyData {
	s.DerivedAtomicIndexGroups = v
	return s
}

func (s *GetHomoAtomicIndexResponseBodyData) Validate() error {
	if s.DerivedAtomicIndexGroups != nil {
		for _, item := range s.DerivedAtomicIndexGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups struct {
	// The name of the source table.
	//
	// example:
	//
	// fct_c21c3ac0af
	GroupKey *string `json:"GroupKey,omitempty" xml:"GroupKey,omitempty"`
	// The list of atomic metric IDs in the current source table group. Call GetAtomicIndex for each ID to query details.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
}

func (s GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) String() string {
	return dara.Prettify(s)
}

func (s GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) GoString() string {
	return s.String()
}

func (s *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) GetGroupKey() *string {
	return s.GroupKey
}

func (s *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) GetIds() []*int64 {
	return s.Ids
}

func (s *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) SetGroupKey(v string) *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups {
	s.GroupKey = &v
	return s
}

func (s *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) SetIds(v []*int64) *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups {
	s.Ids = v
	return s
}

func (s *GetHomoAtomicIndexResponseBodyDataDerivedAtomicIndexGroups) Validate() error {
	return dara.Validate(s)
}
