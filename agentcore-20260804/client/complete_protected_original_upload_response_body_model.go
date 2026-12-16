// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteProtectedOriginalUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CompleteProtectedOriginalUploadResponseBody
	GetCode() *string
	SetData(v *CompleteProtectedOriginalUploadResponseBodyData) *CompleteProtectedOriginalUploadResponseBody
	GetData() *CompleteProtectedOriginalUploadResponseBodyData
	SetHttpStatusCode(v int32) *CompleteProtectedOriginalUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CompleteProtectedOriginalUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CompleteProtectedOriginalUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CompleteProtectedOriginalUploadResponseBody
	GetSuccess() *bool
}

type CompleteProtectedOriginalUploadResponseBody struct {
	// Returns SUCCESS if the request succeeds, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The registered original asset and its current processing status. ORIGINAL_STORED indicates that the original file is saved but the processing result is not published.
	Data *CompleteProtectedOriginalUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned for the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The processing result of the request. If the request fails, check the cause based on the code.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request. Provide this ID when you troubleshoot issues.
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates that the original file is merged and saved. Call ProcessProtectedOriginal to submit a processing task.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetData() *CompleteProtectedOriginalUploadResponseBodyData {
	return s.Data
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CompleteProtectedOriginalUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetCode(v string) *CompleteProtectedOriginalUploadResponseBody {
	s.Code = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetData(v *CompleteProtectedOriginalUploadResponseBodyData) *CompleteProtectedOriginalUploadResponseBody {
	s.Data = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetHttpStatusCode(v int32) *CompleteProtectedOriginalUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetMessage(v string) *CompleteProtectedOriginalUploadResponseBody {
	s.Message = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetRequestId(v string) *CompleteProtectedOriginalUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) SetSuccess(v bool) *CompleteProtectedOriginalUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteProtectedOriginalUploadResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when you create an asset. If assetId is not specified but clientToken is provided, the platform stably derives the ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite is set to true, a new upload session can be registered for the same asset, and the previously published version continues to be used before the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The valid chunk configuration used for the current asset processing. The explicitly uploaded configuration takes precedence over the knowledge base default values. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. The value is 0 before the first publication. During re-chunking or editing, the published result is still counted.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the original file uploaded for the asset.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Indicates whether the asset is enabled. If the asset is disabled, it does not participate in regular viewing, retrieval, and downloading. Management APIs are still controlled by management permissions.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The file name of the currently uploaded original file. Modifying the display name does not change this value.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The ID of the knowledge base to which the asset belongs.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized error of the current upload or processing. This parameter does not contain internal credentials, paths, or run identifiers.
	LastError *CompleteProtectedOriginalUploadResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches related to retrieval projection do not overwrite old effective values before a new result is published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*CompleteProtectedOriginalUploadResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The name of the asset. By default, the uploaded file name is used. You can call UpdateAsset to modify the display name.
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the published result is available. The value is true if a published version exists and the asset is neither disabled nor deleted. The value may still be true if re-chunking or editing fails, and is false if the first processing fails.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The size of the current original file in bytes. This parameter is not returned before the upload is confirmed. After confirmation, the actual size verified by the OSS HEAD request is returned.
	//
	// example:
	//
	// 102400
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The last modification time of the source file in UTC epoch milliseconds. This parameter is not returned if it is not provided.
	//
	// example:
	//
	// 1793066400000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// The import channel of the asset, such as UPLOAD or OSS. This parameter is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original file source. This parameter is used only for tracing. It does not authorize downloads or trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing are polled by using GetAsset. PENDING indicates waiting for processing, PROCESSING indicates processing, COMPLETED indicates that the publication is completed, and FAILED indicates that the final processing failed and lastError is returned. This parameter does not indicate the result of a historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after a failure, the published result remains readable if the enabled and deleted statuses allow.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace to which the asset belongs.
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetChunkConfiguration() *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetLastError() *CompleteProtectedOriginalUploadResponseBodyDataLastError {
	return s.LastError
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetMetadata() []*CompleteProtectedOriginalUploadResponseBodyDataMetadata {
	return s.Metadata
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetAssetId(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetChunkConfiguration(v *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) *CompleteProtectedOriginalUploadResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetChunkCount(v int32) *CompleteProtectedOriginalUploadResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetContentType(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetCreatedAt(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetEnabled(v bool) *CompleteProtectedOriginalUploadResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetFileName(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.FileName = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetKnowledgeBaseId(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetLastError(v *CompleteProtectedOriginalUploadResponseBodyDataLastError) *CompleteProtectedOriginalUploadResponseBodyData {
	s.LastError = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetMetadata(v []*CompleteProtectedOriginalUploadResponseBodyDataMetadata) *CompleteProtectedOriginalUploadResponseBodyData {
	s.Metadata = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetName(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.Name = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetPublishedResultAvailable(v bool) *CompleteProtectedOriginalUploadResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetSizeBytes(v int64) *CompleteProtectedOriginalUploadResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetSourceModifiedTime(v int64) *CompleteProtectedOriginalUploadResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetSourceType(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetSourceUri(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetStatus(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.Status = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetUpdatedAt(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) SetWorkspaceId(v string) *CompleteProtectedOriginalUploadResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyData) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.LastError != nil {
		if err := s.LastError.Validate(); err != nil {
			return err
		}
	}
	if s.Metadata != nil {
		for _, item := range s.Metadata {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration struct {
	// The heading split level. This parameter is required when the strategy is BY_HEADING and ranges from 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk length, which ranges from 1 to 6,000 characters. This parameter uses the character length metric of EB and is not the number of tokens. If this parameter is omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap length in characters. This parameter takes effect only when the strategy is BY_LENGTH. The default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk length. This parameter is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before splitting.
	PreprocessRules *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole and does not use regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunk strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetPreprocessRules() *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetPreprocessRules(v *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetSeparator(v string) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) SetStrategy(v string) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules struct {
	// Specifies whether to remove URLs and email addresses during parsing.
	//
	// example:
	//
	// false
	RemoveUrlsAndEmails *bool `json:"removeUrlsAndEmails,omitempty" xml:"removeUrlsAndEmails,omitempty"`
	// Specifies whether to replace consecutive spaces, line breaks, and tabs with a single space.
	//
	// example:
	//
	// true
	ReplaceConsecutiveWhitespace *bool `json:"replaceConsecutiveWhitespace,omitempty" xml:"replaceConsecutiveWhitespace,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CompleteProtectedOriginalUploadResponseBodyDataLastError struct {
	// The stable product error code. This parameter does not return internal task identifiers, stacks, or storage addresses.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The desensitized error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataLastError) SetCode(v string) *CompleteProtectedOriginalUploadResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataLastError) SetMessage(v string) *CompleteProtectedOriginalUploadResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type CompleteProtectedOriginalUploadResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. The field name cannot be duplicated in the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. If this parameter is omitted or empty during upload, it indicates that no value is assigned and the value is filled by the schema. If this parameter is omitted, null, or an empty string in UpdateAsset, it indicates that the key is deleted. Unsubmitted keys remain unchanged. For DATETIME, ISO 8601 with time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd is accepted.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataMetadata) SetKey(v string) *CompleteProtectedOriginalUploadResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataMetadata) SetValue(v string) *CompleteProtectedOriginalUploadResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}
