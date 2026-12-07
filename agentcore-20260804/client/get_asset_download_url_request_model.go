// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetDownloadUrlRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAssetDownloadUrlRequest struct {
}

func (s GetAssetDownloadUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAssetDownloadUrlRequest) GoString() string {
	return s.String()
}

func (s *GetAssetDownloadUrlRequest) Validate() error {
	return dara.Validate(s)
}
