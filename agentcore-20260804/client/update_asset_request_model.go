// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateAssetRequestBody) *UpdateAssetRequest
	GetBody() *UpdateAssetRequestBody
}

type UpdateAssetRequest struct {
	// Provide at least one of the following: name, enabled, metadata, or chunkConfiguration.
	//
	// This parameter is required.
	Body *UpdateAssetRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetRequest) GoString() string {
	return s.String()
}

func (s *UpdateAssetRequest) GetBody() *UpdateAssetRequestBody {
	return s.Body
}

func (s *UpdateAssetRequest) SetBody(v *UpdateAssetRequestBody) *UpdateAssetRequest {
	s.Body = v
	return s
}

func (s *UpdateAssetRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAssetRequestBody struct {
	// In the first phase, only AUTO and BY_SEPARATOR are supported, and maxChunkSize ranges from 1 to 6,000 characters. In the UPLOADING state, only the configuration snapshot is updated and used after the upload is confirmed. In the COMPLETED state, the asset is asynchronously re-parsed, chunked, and vectorized according to the new policy. Rebuilding chunks overwrites manual text and start/stop modifications. The FAILED state does not support retries. The PENDING, PROCESSING, DELETING, and DELETED states also return InvalidAssetState. Before asynchronous processing succeeds and conditional publication occurs, old results must still pass validation against current permissions, enabled status, and deletion status. If enabled=false is included in the same request, regular reading is stopped immediately.
	//
	// example:
	//
	// {"strategy":"AUTO","maxChunkSize":1000}
	ChunkConfiguration *UpdateAssetRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// Specifies whether the asset is enabled. If set to false, the asset does not participate in regular viewing, retrieval, and downloading.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Only fields declared in metadataSchema are allowed. Fields are incrementally merged by key, and unprovided keys are retained. Omitting the value, setting it to null, or setting it to an empty string indicates that the key is deleted. An empty array does not modify any keys. Fixed value or system variable fields cannot be overwritten or deleted by customers, and the backend rejects such modifications. Changes that affect retrieval projections are published with the new generation. Before publication, old results are still validated against current permissions, enabled status, and deletion status. When submitted together with chunkConfiguration, new chunks use the merged metadata.
	//
	// example:
	//
	// [{"key":"category","value":"manual"}]
	Metadata []*UpdateAssetRequestBodyMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// The updated display name. It can be up to 255 characters in length and does not change the content of the original file.
	//
	// example:
	//
	// Product user guide
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s UpdateAssetRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateAssetRequestBody) GetChunkConfiguration() *UpdateAssetRequestBodyChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateAssetRequestBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateAssetRequestBody) GetMetadata() []*UpdateAssetRequestBodyMetadata {
	return s.Metadata
}

func (s *UpdateAssetRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateAssetRequestBody) SetChunkConfiguration(v *UpdateAssetRequestBodyChunkConfiguration) *UpdateAssetRequestBody {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateAssetRequestBody) SetEnabled(v bool) *UpdateAssetRequestBody {
	s.Enabled = &v
	return s
}

func (s *UpdateAssetRequestBody) SetMetadata(v []*UpdateAssetRequestBodyMetadata) *UpdateAssetRequestBody {
	s.Metadata = v
	return s
}

func (s *UpdateAssetRequestBody) SetName(v string) *UpdateAssetRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateAssetRequestBody) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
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

type UpdateAssetRequestBodyChunkConfiguration struct {
	// The heading chunking level. This parameter is required when the strategy is BY_HEADING, and the value ranges from 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are retained in the text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size, which ranges from 1 to 6,000 characters. It follows the character length metric of EB and is not the number of tokens. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size. This parameter takes effect only for BY_LENGTH. The unit is characters, and the default value is 0. A valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateAssetRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole and does not use regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. When creating or updating a configuration, only AUTO and BY_SEPARATOR are accepted in the first phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateAssetRequestBodyChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetRequestBodyChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetPreprocessRules() *UpdateAssetRequestBodyChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateAssetRequestBodyChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetHeadingLevel(v int32) *UpdateAssetRequestBodyChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetMaxChunkSize(v int32) *UpdateAssetRequestBodyChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetOverlapSize(v int32) *UpdateAssetRequestBodyChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetPreprocessRules(v *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) *UpdateAssetRequestBodyChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetSeparator(v string) *UpdateAssetRequestBodyChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) SetStrategy(v string) *UpdateAssetRequestBodyChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAssetRequestBodyChunkConfigurationPreprocessRules struct {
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

func (s UpdateAssetRequestBodyChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetRequestBodyChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateAssetRequestBodyChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateAssetRequestBodyChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateAssetRequestBodyChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateAssetRequestBodyMetadata struct {
	// The name of the field declared in metadataSchema. It must not be duplicated in the same request. Fixed value and system variable fields are generated by the server and cannot be overwritten by customers.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. Omitting the value or providing an empty value during upload indicates that no value is assigned, and it is populated by the schema. In UpdateAsset, omitting the value, setting it to null, or setting it to an empty string indicates that the key is deleted, and unsubmitted keys remain unchanged. For DATETIME, ISO 8601 with time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd is accepted.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s UpdateAssetRequestBodyMetadata) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetRequestBodyMetadata) GoString() string {
	return s.String()
}

func (s *UpdateAssetRequestBodyMetadata) GetKey() *string {
	return s.Key
}

func (s *UpdateAssetRequestBodyMetadata) GetValue() *string {
	return s.Value
}

func (s *UpdateAssetRequestBodyMetadata) SetKey(v string) *UpdateAssetRequestBodyMetadata {
	s.Key = &v
	return s
}

func (s *UpdateAssetRequestBodyMetadata) SetValue(v string) *UpdateAssetRequestBodyMetadata {
	s.Value = &v
	return s
}

func (s *UpdateAssetRequestBodyMetadata) Validate() error {
	return dara.Validate(s)
}
