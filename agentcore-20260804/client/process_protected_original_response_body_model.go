// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessProtectedOriginalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ProcessProtectedOriginalResponseBody
	GetCode() *string
	SetData(v *ProcessProtectedOriginalResponseBodyData) *ProcessProtectedOriginalResponseBody
	GetData() *ProcessProtectedOriginalResponseBodyData
	SetHttpStatusCode(v int32) *ProcessProtectedOriginalResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ProcessProtectedOriginalResponseBody
	GetMessage() *string
	SetRequestId(v string) *ProcessProtectedOriginalResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ProcessProtectedOriginalResponseBody
	GetSuccess() *bool
}

type ProcessProtectedOriginalResponseBody struct {
	// Returns SUCCESS if the request succeeds, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The current asset and its processing status.
	Data *ProcessProtectedOriginalResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// Indicates whether the request is successful. A value of true indicates that the processing task is accepted. Query the publishedResultAvailable field of the asset to check whether the processing result is published.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ProcessProtectedOriginalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBody) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBody) GetCode() *string {
	return s.Code
}

func (s *ProcessProtectedOriginalResponseBody) GetData() *ProcessProtectedOriginalResponseBodyData {
	return s.Data
}

func (s *ProcessProtectedOriginalResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ProcessProtectedOriginalResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ProcessProtectedOriginalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ProcessProtectedOriginalResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ProcessProtectedOriginalResponseBody) SetCode(v string) *ProcessProtectedOriginalResponseBody {
	s.Code = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetData(v *ProcessProtectedOriginalResponseBodyData) *ProcessProtectedOriginalResponseBody {
	s.Data = v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetHttpStatusCode(v int32) *ProcessProtectedOriginalResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetMessage(v string) *ProcessProtectedOriginalResponseBody {
	s.Message = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetRequestId(v string) *ProcessProtectedOriginalResponseBody {
	s.RequestId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetSuccess(v bool) *ProcessProtectedOriginalResponseBody {
	s.Success = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ProcessProtectedOriginalResponseBodyData struct {
	// The stable ID of the asset. You can specify this ID when you create an asset. If you do not specify assetId but provide clientToken, the platform derives a stable ID based on the resource scope and clientToken. If neither is provided, a new asset is created for each request. If overwrite=true, you can register a new upload session for the same asset, and the old published version continues to be used before the new result is published.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The effective chunk configuration used for the current asset processing. The explicit configuration uploaded takes precedence over the knowledge base default values. Subsequent modifications to the knowledge base configuration do not change this snapshot.
	ChunkConfiguration *ProcessProtectedOriginalResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The total number of chunks in the currently published result. The value is 0 before the first publication. During re-chunking or editing, the published result is still counted.
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// The MIME type of the uploaded original file for the asset.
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
	// Specifies whether the asset is enabled. If disabled, the asset does not participate in regular viewing, retrieval, and downloading. Management APIs are still controlled by management permissions.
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
	// The knowledge base to which the asset belongs.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The masked error of the current upload or processing. It does not contain internal credentials, paths, or run identifiers.
	LastError *ProcessProtectedOriginalResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The complete list of effective metadata key-value pairs, including constants and system variable results. Patches related to retrieval projection do not overwrite old effective values before new results are published.
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*ProcessProtectedOriginalResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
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
	// The size of the current original file in bytes. This field is not returned before the upload is confirmed. After confirmation, the actual size verified by an OSS HEAD request is returned.
	//
	// example:
	//
	// 102400
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The last modification time of the source file in UTC epoch milliseconds. This field is not returned if the time is not provided.
	//
	// example:
	//
	// 1793066400000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// The import channel of the asset, such as UPLOAD or OSS. This is recorded by the platform based on the trusted access path and is not used to grant access permissions.
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The URI of the original file source. This is used only for tracing. It does not authorize downloads or trigger server-side fetching.
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// The current upload or processing status of the document. Upload, rebuild, and chunk body editing are all polled by using GetAsset. PENDING indicates that the task is waiting to be processed, PROCESSING indicates that the task is being processed, COMPLETED indicates that the publication is complete, and FAILED indicates that the final processing failed and lastError is returned. This field does not indicate the result of a specific historical request. No readable result is available if the first processing fails. During overwrite upload, rebuild, or editing, and after a failure, the published result remains readable if the enabled and deleted statuses allow it.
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

func (s ProcessProtectedOriginalResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyData) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *ProcessProtectedOriginalResponseBodyData) GetChunkConfiguration() *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ProcessProtectedOriginalResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *ProcessProtectedOriginalResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *ProcessProtectedOriginalResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ProcessProtectedOriginalResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *ProcessProtectedOriginalResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *ProcessProtectedOriginalResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ProcessProtectedOriginalResponseBodyData) GetLastError() *ProcessProtectedOriginalResponseBodyDataLastError {
	return s.LastError
}

func (s *ProcessProtectedOriginalResponseBodyData) GetMetadata() []*ProcessProtectedOriginalResponseBodyDataMetadata {
	return s.Metadata
}

func (s *ProcessProtectedOriginalResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ProcessProtectedOriginalResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *ProcessProtectedOriginalResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ProcessProtectedOriginalResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ProcessProtectedOriginalResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ProcessProtectedOriginalResponseBodyData) SetAssetId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetChunkConfiguration(v *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) *ProcessProtectedOriginalResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetChunkCount(v int32) *ProcessProtectedOriginalResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetContentType(v string) *ProcessProtectedOriginalResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetCreatedAt(v string) *ProcessProtectedOriginalResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetEnabled(v bool) *ProcessProtectedOriginalResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetFileName(v string) *ProcessProtectedOriginalResponseBodyData {
	s.FileName = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetKnowledgeBaseId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetLastError(v *ProcessProtectedOriginalResponseBodyDataLastError) *ProcessProtectedOriginalResponseBodyData {
	s.LastError = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetMetadata(v []*ProcessProtectedOriginalResponseBodyDataMetadata) *ProcessProtectedOriginalResponseBodyData {
	s.Metadata = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetName(v string) *ProcessProtectedOriginalResponseBodyData {
	s.Name = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetPublishedResultAvailable(v bool) *ProcessProtectedOriginalResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSizeBytes(v int64) *ProcessProtectedOriginalResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceModifiedTime(v int64) *ProcessProtectedOriginalResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceType(v string) *ProcessProtectedOriginalResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceUri(v string) *ProcessProtectedOriginalResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetStatus(v string) *ProcessProtectedOriginalResponseBodyData {
	s.Status = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetUpdatedAt(v string) *ProcessProtectedOriginalResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetWorkspaceId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) Validate() error {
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

type ProcessProtectedOriginalResponseBodyDataChunkConfiguration struct {
	// The heading level for splitting. This field is required when the strategy is BY_HEADING, and the value ranges from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent splitting. This field is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size, which ranges from 1 to 6,000 characters. This follows the character length metric of EB and is not the number of tokens. If this field is omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size in characters. This field takes effect only when the strategy is BY_LENGTH. The default value is 0. The valid value must be greater than or equal to 0 and less than the effective maxChunkSize. The size after overlapping must not exceed the maximum chunk size. This field is ignored for other strategies and is verified by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before splitting.
	PreprocessRules *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This field is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This field is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetPreprocessRules() *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetPreprocessRules(v *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetSeparator(v string) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetStrategy(v string) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ProcessProtectedOriginalResponseBodyDataLastError struct {
	// The stable product error code. Internal task identifiers, stacks, or storage addresses are not returned.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The masked error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) SetCode(v string) *ProcessProtectedOriginalResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) SetMessage(v string) *ProcessProtectedOriginalResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type ProcessProtectedOriginalResponseBodyDataMetadata struct {
	// The field name declared in metadataSchema. It must be unique within the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. If omitted or empty during upload, it indicates that no value is assigned and the schema fills it. In UpdateAsset, omitting, null, or an empty string indicates that the key is deleted, and unsubmitted keys remain unchanged. For DATETIME, the value accepts ISO 8601 format with a time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) SetKey(v string) *ProcessProtectedOriginalResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) SetValue(v string) *ProcessProtectedOriginalResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}
