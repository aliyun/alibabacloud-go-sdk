// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSetRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateDataSetRecordResponseBody
	GetData() *string
	SetRequestId(v string) *CreateDataSetRecordResponseBody
	GetRequestId() *string
}

type CreateDataSetRecordResponseBody struct {
	// The primary key value of the created record.
	//
	// example:
	//
	// tf-t0-3-record
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// B32A6AC4-9D33-4A2B-89D4-9116B51E7F50
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDataSetRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSetRecordResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDataSetRecordResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateDataSetRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDataSetRecordResponseBody) SetData(v string) *CreateDataSetRecordResponseBody {
	s.Data = &v
	return s
}

func (s *CreateDataSetRecordResponseBody) SetRequestId(v string) *CreateDataSetRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDataSetRecordResponseBody) Validate() error {
	return dara.Validate(s)
}
