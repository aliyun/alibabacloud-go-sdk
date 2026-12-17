// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMediaConvertTemplateGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AddMediaConvertTemplateGroupResponseBody
	GetRequestId() *string
	SetTranscodeTemplateGroupId(v string) *AddMediaConvertTemplateGroupResponseBody
	GetTranscodeTemplateGroupId() *string
}

type AddMediaConvertTemplateGroupResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 25818875-5F78-4AF6-D7393642CA58****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the transcoding template group.
	//
	// example:
	//
	// 34e908aa4024af7821c31f93a2a****
	TranscodeTemplateGroupId *string `json:"TranscodeTemplateGroupId,omitempty" xml:"TranscodeTemplateGroupId,omitempty"`
}

func (s AddMediaConvertTemplateGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddMediaConvertTemplateGroupResponseBody) GoString() string {
	return s.String()
}

func (s *AddMediaConvertTemplateGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddMediaConvertTemplateGroupResponseBody) GetTranscodeTemplateGroupId() *string {
	return s.TranscodeTemplateGroupId
}

func (s *AddMediaConvertTemplateGroupResponseBody) SetRequestId(v string) *AddMediaConvertTemplateGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddMediaConvertTemplateGroupResponseBody) SetTranscodeTemplateGroupId(v string) *AddMediaConvertTemplateGroupResponseBody {
	s.TranscodeTemplateGroupId = &v
	return s
}

func (s *AddMediaConvertTemplateGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
