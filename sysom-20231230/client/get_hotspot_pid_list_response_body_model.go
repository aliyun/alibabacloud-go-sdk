// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHotspotPidListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetHotspotPidListResponseBody
	GetCode() *string
	SetData(v *GetHotspotPidListResponseBodyData) *GetHotspotPidListResponseBody
	GetData() *GetHotspotPidListResponseBodyData
	SetMessage(v string) *GetHotspotPidListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetHotspotPidListResponseBody
	GetRequestId() *string
}

type GetHotspotPidListResponseBody struct {
	// The error code.
	//
	// example:
	//
	// SysomOpenAPI.InvalidParameter
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The returned data.
	Data *GetHotspotPidListResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The returned message.
	//
	// example:
	//
	// Success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 2D693121-C925-5154-8DF6-C09A8B369822
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetHotspotPidListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotPidListResponseBody) GoString() string {
	return s.String()
}

func (s *GetHotspotPidListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetHotspotPidListResponseBody) GetData() *GetHotspotPidListResponseBodyData {
	return s.Data
}

func (s *GetHotspotPidListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetHotspotPidListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetHotspotPidListResponseBody) SetCode(v string) *GetHotspotPidListResponseBody {
	s.Code = &v
	return s
}

func (s *GetHotspotPidListResponseBody) SetData(v *GetHotspotPidListResponseBodyData) *GetHotspotPidListResponseBody {
	s.Data = v
	return s
}

func (s *GetHotspotPidListResponseBody) SetMessage(v string) *GetHotspotPidListResponseBody {
	s.Message = &v
	return s
}

func (s *GetHotspotPidListResponseBody) SetRequestId(v string) *GetHotspotPidListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetHotspotPidListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHotspotPidListResponseBodyData struct {
	// The name of the pod to query.
	//
	// example:
	//
	// sm-20--ee233716-be50-4fe5-83fb-b75ab0476105
	Cgroup *string `json:"cgroup,omitempty" xml:"cgroup,omitempty"`
	// The list of column names.
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// The scope of the pod query.
	//
	// example:
	//
	// all
	PodScope *string `json:"podScope,omitempty" xml:"podScope,omitempty"`
	// The name of the table to query.
	//
	// example:
	//
	// prof_atp_java
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The list of process information.
	Values [][]*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s GetHotspotPidListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetHotspotPidListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetHotspotPidListResponseBodyData) GetCgroup() *string {
	return s.Cgroup
}

func (s *GetHotspotPidListResponseBodyData) GetColumns() []*string {
	return s.Columns
}

func (s *GetHotspotPidListResponseBodyData) GetPodScope() *string {
	return s.PodScope
}

func (s *GetHotspotPidListResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetHotspotPidListResponseBodyData) GetValues() [][]*string {
	return s.Values
}

func (s *GetHotspotPidListResponseBodyData) SetCgroup(v string) *GetHotspotPidListResponseBodyData {
	s.Cgroup = &v
	return s
}

func (s *GetHotspotPidListResponseBodyData) SetColumns(v []*string) *GetHotspotPidListResponseBodyData {
	s.Columns = v
	return s
}

func (s *GetHotspotPidListResponseBodyData) SetPodScope(v string) *GetHotspotPidListResponseBodyData {
	s.PodScope = &v
	return s
}

func (s *GetHotspotPidListResponseBodyData) SetTable(v string) *GetHotspotPidListResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetHotspotPidListResponseBodyData) SetValues(v [][]*string) *GetHotspotPidListResponseBodyData {
	s.Values = v
	return s
}

func (s *GetHotspotPidListResponseBodyData) Validate() error {
	return dara.Validate(s)
}
