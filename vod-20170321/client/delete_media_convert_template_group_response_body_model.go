// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMediaConvertTemplateGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNonExistTranscodeTemplateIds(v []*string) *DeleteMediaConvertTemplateGroupResponseBody
	GetNonExistTranscodeTemplateIds() []*string
	SetRequestId(v string) *DeleteMediaConvertTemplateGroupResponseBody
	GetRequestId() *string
}

type DeleteMediaConvertTemplateGroupResponseBody struct {
	// The list of transcoding template IDs in the request that do not belong to the transcoding template group. This parameter is returned only when templates are deleted one by one (ForceDelGroup=false) and invalid template IDs exist.
	NonExistTranscodeTemplateIds []*string `json:"NonExistTranscodeTemplateIds,omitempty" xml:"NonExistTranscodeTemplateIds,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 25818875-5F78-4AF6-D7393642CA58****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteMediaConvertTemplateGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteMediaConvertTemplateGroupResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteMediaConvertTemplateGroupResponseBody) GetNonExistTranscodeTemplateIds() []*string {
	return s.NonExistTranscodeTemplateIds
}

func (s *DeleteMediaConvertTemplateGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteMediaConvertTemplateGroupResponseBody) SetNonExistTranscodeTemplateIds(v []*string) *DeleteMediaConvertTemplateGroupResponseBody {
	s.NonExistTranscodeTemplateIds = v
	return s
}

func (s *DeleteMediaConvertTemplateGroupResponseBody) SetRequestId(v string) *DeleteMediaConvertTemplateGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteMediaConvertTemplateGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
