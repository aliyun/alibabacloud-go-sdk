// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetMediaInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMediaIds(v []*string) *BatchGetMediaInfosRequest
	GetMediaIds() []*string
}

type BatchGetMediaInfosRequest struct {
	// 媒资 ID 数组。
	MediaIds []*string `json:"MediaIds,omitempty" xml:"MediaIds,omitempty" type:"Repeated"`
}

func (s BatchGetMediaInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediaInfosRequest) GoString() string {
	return s.String()
}

func (s *BatchGetMediaInfosRequest) GetMediaIds() []*string {
	return s.MediaIds
}

func (s *BatchGetMediaInfosRequest) SetMediaIds(v []*string) *BatchGetMediaInfosRequest {
	s.MediaIds = v
	return s
}

func (s *BatchGetMediaInfosRequest) Validate() error {
	return dara.Validate(s)
}
