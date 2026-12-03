// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecordFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteRecordFileResponseBody
	GetRequestId() *string
}

type DeleteRecordFileResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteRecordFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecordFileResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteRecordFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteRecordFileResponseBody) SetRequestId(v string) *DeleteRecordFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteRecordFileResponseBody) Validate() error {
	return dara.Validate(s)
}
