// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomEventNameResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *CreateFileDetectCustomEventNameResponseBody
	GetId() *int64
	SetRequestId(v string) *CreateFileDetectCustomEventNameResponseBody
	GetRequestId() *string
}

type CreateFileDetectCustomEventNameResponseBody struct {
	// The threat tag ID.
	//
	// example:
	//
	// 51880
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C8487EF-50C2-54BB-8634-10F8C35D****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateFileDetectCustomEventNameResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomEventNameResponseBody) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomEventNameResponseBody) GetId() *int64 {
	return s.Id
}

func (s *CreateFileDetectCustomEventNameResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateFileDetectCustomEventNameResponseBody) SetId(v int64) *CreateFileDetectCustomEventNameResponseBody {
	s.Id = &v
	return s
}

func (s *CreateFileDetectCustomEventNameResponseBody) SetRequestId(v string) *CreateFileDetectCustomEventNameResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateFileDetectCustomEventNameResponseBody) Validate() error {
	return dara.Validate(s)
}
