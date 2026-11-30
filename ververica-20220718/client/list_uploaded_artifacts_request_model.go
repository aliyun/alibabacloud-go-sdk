// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadedArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListUploadedArtifactsRequest struct {
}

func (s ListUploadedArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUploadedArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListUploadedArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
