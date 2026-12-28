// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAudioAppAndBindingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateAudioAppAndBindingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateAudioAppAndBindingResponseBody
	GetSuccess() *bool
}

type UpdateAudioAppAndBindingResponseBody struct {
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateAudioAppAndBindingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAudioAppAndBindingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateAudioAppAndBindingResponseBody) SetRequestId(v string) *UpdateAudioAppAndBindingResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAudioAppAndBindingResponseBody) SetSuccess(v bool) *UpdateAudioAppAndBindingResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateAudioAppAndBindingResponseBody) Validate() error {
	return dara.Validate(s)
}
