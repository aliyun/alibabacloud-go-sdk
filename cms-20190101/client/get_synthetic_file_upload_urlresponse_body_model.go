// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSyntheticFileUploadURLResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *GetSyntheticFileUploadURLResponseBody
	GetFileName() *string
	SetRequestId(v string) *GetSyntheticFileUploadURLResponseBody
	GetRequestId() *string
	SetUploadURL(v string) *GetSyntheticFileUploadURLResponseBody
	GetUploadURL() *string
}

type GetSyntheticFileUploadURLResponseBody struct {
	// The file name corresponding to the upload URL. If a non-empty file name is provided, the server removes the extension and appends a UUID and a millisecond timestamp to generate this name.
	//
	// example:
	//
	// root-ca_6fb87420-8de3-46c7-9a62-578adf053c11_1767225600000
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// Id of the request
	//
	// example:
	//
	// F327B14E-7C6D-4912-A8F4-E9A12A7B5C63
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The OSS pre-signed URL used to upload the file. The URL is valid for 900 seconds. Use the `PUT` method to upload the file and set `Content-Type` to `application/x-www-form-urlencoded`. The example omits signature parameters. Use the complete temporary URL returned by the API operation for actual uploads.
	//
	// example:
	//
	// https://example.com/uploads/root-ca_6fb87420-8de3-46c7-9a62-578adf053c11_1767225600000
	UploadURL *string `json:"UploadURL,omitempty" xml:"UploadURL,omitempty"`
}

func (s GetSyntheticFileUploadURLResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSyntheticFileUploadURLResponseBody) GoString() string {
	return s.String()
}

func (s *GetSyntheticFileUploadURLResponseBody) GetFileName() *string {
	return s.FileName
}

func (s *GetSyntheticFileUploadURLResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSyntheticFileUploadURLResponseBody) GetUploadURL() *string {
	return s.UploadURL
}

func (s *GetSyntheticFileUploadURLResponseBody) SetFileName(v string) *GetSyntheticFileUploadURLResponseBody {
	s.FileName = &v
	return s
}

func (s *GetSyntheticFileUploadURLResponseBody) SetRequestId(v string) *GetSyntheticFileUploadURLResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSyntheticFileUploadURLResponseBody) SetUploadURL(v string) *GetSyntheticFileUploadURLResponseBody {
	s.UploadURL = &v
	return s
}

func (s *GetSyntheticFileUploadURLResponseBody) Validate() error {
	return dara.Validate(s)
}
