// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAudioAppResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *CreateAudioAppResponseBody
	GetAppId() *string
	SetRequestId(v string) *CreateAudioAppResponseBody
	GetRequestId() *string
}

type CreateAudioAppResponseBody struct {
	AppId     *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAudioAppResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAudioAppResponseBody) GetAppId() *string {
	return s.AppId
}

func (s *CreateAudioAppResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAudioAppResponseBody) SetAppId(v string) *CreateAudioAppResponseBody {
	s.AppId = &v
	return s
}

func (s *CreateAudioAppResponseBody) SetRequestId(v string) *CreateAudioAppResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAudioAppResponseBody) Validate() error {
	return dara.Validate(s)
}
