// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsConsumerResetOffsetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OnsConsumerResetOffsetResponseBody
	GetRequestId() *string
}

type OnsConsumerResetOffsetResponseBody struct {
	// The request ID. This is a common parameter. Each request has a unique ID that can be used for troubleshooting.
	//
	// example:
	//
	// D52C68F8-EC5D-4294-BFFF-1A6A25AF****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OnsConsumerResetOffsetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OnsConsumerResetOffsetResponseBody) GoString() string {
	return s.String()
}

func (s *OnsConsumerResetOffsetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OnsConsumerResetOffsetResponseBody) SetRequestId(v string) *OnsConsumerResetOffsetResponseBody {
	s.RequestId = &v
	return s
}

func (s *OnsConsumerResetOffsetResponseBody) Validate() error {
	return dara.Validate(s)
}
