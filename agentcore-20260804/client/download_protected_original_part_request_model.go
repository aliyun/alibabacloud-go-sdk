// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadProtectedOriginalPartRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DownloadProtectedOriginalPartRequest struct {
}

func (s DownloadProtectedOriginalPartRequest) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalPartRequest) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalPartRequest) Validate() error {
	return dara.Validate(s)
}
