// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetMediaInfosShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMediaIdsShrink(v string) *BatchGetMediaInfosShrinkRequest
	GetMediaIdsShrink() *string
}

type BatchGetMediaInfosShrinkRequest struct {
	// 媒资 ID 数组。
	MediaIdsShrink *string `json:"MediaIds,omitempty" xml:"MediaIds,omitempty"`
}

func (s BatchGetMediaInfosShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediaInfosShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchGetMediaInfosShrinkRequest) GetMediaIdsShrink() *string {
	return s.MediaIdsShrink
}

func (s *BatchGetMediaInfosShrinkRequest) SetMediaIdsShrink(v string) *BatchGetMediaInfosShrinkRequest {
	s.MediaIdsShrink = &v
	return s
}

func (s *BatchGetMediaInfosShrinkRequest) Validate() error {
	return dara.Validate(s)
}
