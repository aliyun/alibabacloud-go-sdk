// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBlindWatermarkBucketResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateBlindWatermarkBucketResponseBody
	GetRequestId() *string
}

type CreateBlindWatermarkBucketResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateBlindWatermarkBucketResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateBlindWatermarkBucketResponseBody) GoString() string {
	return s.String()
}

func (s *CreateBlindWatermarkBucketResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateBlindWatermarkBucketResponseBody) SetRequestId(v string) *CreateBlindWatermarkBucketResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateBlindWatermarkBucketResponseBody) Validate() error {
	return dara.Validate(s)
}
