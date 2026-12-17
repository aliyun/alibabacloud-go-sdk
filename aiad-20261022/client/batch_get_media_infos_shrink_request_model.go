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
	// The array of media asset IDs to query. A maximum of 100 items are allowed, and duplicate items count towards the limit. If an empty array is passed, both result lists are empty.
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
