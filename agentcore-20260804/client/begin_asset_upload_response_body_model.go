// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBeginAssetUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BeginAssetUploadResponseBody
	GetCode() *string
	SetData(v *BeginAssetUploadResponseBodyData) *BeginAssetUploadResponseBody
	GetData() *BeginAssetUploadResponseBodyData
	SetHttpStatusCode(v int32) *BeginAssetUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BeginAssetUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *BeginAssetUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BeginAssetUploadResponseBody
	GetSuccess() *bool
}

type BeginAssetUploadResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The upload information. It includes the assetId, uploadId, actual status, and contentType, as well as the uploadUrl, headers, and expiresAt for a valid UPLOADING session. When a Begin operation with a sourceETag reuses the current upload target, it may return PENDING, PROCESSING, or COMPLETED. In this case, the upload URL is not returned, and no further upload or confirmation is required. Determine whether the upload is complete based on the status. An explicit replay with the same clientToken and no sourceETag in the PENDING state still requires submitting the scheduling through CompleteAssetUpload. After the PUT upload is complete, you must pass this uploadId back to CompleteAssetUpload. The uploadUrl uniformly uses the public endpoint of Object Storage Service (OSS). No fixed upload method or fixed size limit is returned. The expiration of the signature does not indicate that the upload intent is invalid.
	Data *BeginAssetUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s BeginAssetUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadResponseBody) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *BeginAssetUploadResponseBody) GetData() *BeginAssetUploadResponseBodyData {
	return s.Data
}

func (s *BeginAssetUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BeginAssetUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BeginAssetUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BeginAssetUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BeginAssetUploadResponseBody) SetCode(v string) *BeginAssetUploadResponseBody {
	s.Code = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetData(v *BeginAssetUploadResponseBodyData) *BeginAssetUploadResponseBody {
	s.Data = v
	return s
}

func (s *BeginAssetUploadResponseBody) SetHttpStatusCode(v int32) *BeginAssetUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetMessage(v string) *BeginAssetUploadResponseBody {
	s.Message = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetRequestId(v string) *BeginAssetUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetSuccess(v bool) *BeginAssetUploadResponseBody {
	s.Success = &v
	return s
}

func (s *BeginAssetUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BeginAssetUploadResponseBodyData struct {
	// The stable ID of the asset to which this upload belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The MIME type of the original file after platform verification or inference. When the upload signature is returned, it is consistent with the Content-Type in the headers and must be carried as-is during the upload.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The ISO 8601 UTC time. It is returned only with the uploadUrl of a valid UPLOADING session. You can obtain the refreshed signature when an idempotent replay of the client token (which must be explicitly provided and match the token saved by the most recent Begin operation) or source version deduplication hits a valid upload session. The expiration of the signature does not mean that the upload intent is expired.
	//
	// example:
	//
	// 2026-10-27T02:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The signed request headers that must be carried as-is during the upload. It is returned only with the uploadUrl of a valid UPLOADING session. It includes the Content-Type and the headers required for the non-overwrite constraint. Do not add, modify, or omit the headers that participate in the signature. Old upload URLs must not overwrite existing original file objects.
	//
	// example:
	//
	// {"Content-Type":"application/pdf"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The status of a newly registered upload is UPLOADING. An idempotent replay of the client token (which must be explicitly provided and match the token saved by the most recent Begin operation) or source version deduplication returns the actual status. A URL is issued only when the status is UPLOADING and the upload intent is valid. When a Begin operation with a sourceETag reuses the current upload target, it may return PENDING, PROCESSING, or COMPLETED, and no further upload or confirmation is required. A PENDING status submits the scheduling with the same taskKey without incrementing the processing generation. An explicit replay with the same clientToken and no sourceETag in the PENDING state still requires submitting the scheduling through CompleteAssetUpload. An identical version does not indicate that the processing is complete. If the idempotent match of the client token hits a FAILED status, the failed status is returned. If a new upload intent encounters a FAILED status or an expired upload intent, a new session is created according to the rules.
	//
	// example:
	//
	// UPLOADING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The stable identifier of this upload session. It is required when you call CompleteAssetUpload after the PUT upload is complete. The current uploadId and processing generation are reused when the clientToken provided by the client matches the token saved by the most recent Begin operation and the canonicalized request is identical, or when a stable assetId and overwrite=true are specified and the sourceETag deduplication condition is met. Source version deduplication does not require a clientToken. Other valid new upload intents generate a new uploadId and internal original file path. If no clientToken is provided, cross-request retry idempotence is not guaranteed.
	//
	// example:
	//
	// upload-001
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
	// The short-term presigned PUT URL exclusively for the original file object of this asset. It uniformly uses the public endpoint of Object Storage Service (OSS) and is returned only when the status is UPLOADING and the upload intent is valid. An idempotent replay of the client token (which must be explicitly provided and match the token saved by the most recent Begin operation) or source version deduplication that hits a valid upload session refreshes the signature for the same object path. It is not used to overwrite an original file that has been confirmed as uploaded. It is not returned for PENDING, PROCESSING, COMPLETED, or FAILED statuses. Do not record it in common logs.
	//
	// example:
	//
	// https://example.com/tenants/1234567890123456/workspaces/ws-001/kb/kb-001/assets/asset-001/original/upload-001/source?signature=REDACTED
	UploadUrl *string `json:"uploadUrl,omitempty" xml:"uploadUrl,omitempty"`
}

func (s BeginAssetUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *BeginAssetUploadResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *BeginAssetUploadResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *BeginAssetUploadResponseBodyData) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BeginAssetUploadResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *BeginAssetUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *BeginAssetUploadResponseBodyData) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *BeginAssetUploadResponseBodyData) SetAssetId(v string) *BeginAssetUploadResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetContentType(v string) *BeginAssetUploadResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetExpiresAt(v string) *BeginAssetUploadResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetHeaders(v map[string]*string) *BeginAssetUploadResponseBodyData {
	s.Headers = v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetStatus(v string) *BeginAssetUploadResponseBodyData {
	s.Status = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetUploadId(v string) *BeginAssetUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetUploadUrl(v string) *BeginAssetUploadResponseBodyData {
	s.UploadUrl = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) Validate() error {
	return dara.Validate(s)
}
