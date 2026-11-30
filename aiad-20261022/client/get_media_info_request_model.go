// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMediaId(v string) *GetMediaInfoRequest
	GetMediaId() *string
}

type GetMediaInfoRequest struct {
	// 媒资业务 ID。
	//
	// This parameter is required.
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
}

func (s GetMediaInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMediaInfoRequest) GoString() string {
	return s.String()
}

func (s *GetMediaInfoRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *GetMediaInfoRequest) SetMediaId(v string) *GetMediaInfoRequest {
	s.MediaId = &v
	return s
}

func (s *GetMediaInfoRequest) Validate() error {
	return dara.Validate(s)
}
