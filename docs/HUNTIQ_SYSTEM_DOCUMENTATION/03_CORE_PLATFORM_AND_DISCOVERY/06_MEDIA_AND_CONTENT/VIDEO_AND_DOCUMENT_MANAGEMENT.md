# Video and Document Management

**Document ID:** 03/06/VIDEO_AND_DOCUMENT_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** NOT_IMPLEMENTED

## Current State

HUNTIQ currently supports only image uploads for listings and profiles. Video and document (PDF, DOCX) uploads are **NOT_IMPLEMENTED**.

## Use Cases for Video Support

Video would add significant value for:
- **Vehicle listings:** Walk-around videos showing car condition
- **Property listings:** Room-tour videos for rentals
- **Service listings:** Portfolio showcase videos
- **Job applicants:** Introduction video attached to professional profile

## Use Cases for Document Support

PDF/document support would add value for:
- **Job listings:** Company profile PDF attached to employer listing
- **Professional profiles:** CV/resume upload for job seekers
- **Entity profiles:** Business registration certificate upload
- **SYS_MED listings:** Selling digital document products (reports, templates)

## Proposed Architecture for Future Implementation

### Video Uploads
1. User uploads video via a dedicated video upload endpoint
2. Video is stored to object storage
3. A background transcoding job converts the video to web-optimized formats (MP4, WebP thumbnails)
4. Transcoded versions are stored and the listing is updated with the video URL
5. Video player component is added to the listing detail page in the frontend

**Complexity:** High — requires video transcoding infrastructure (FFmpeg or cloud transcoding service)

### Document Uploads
1. User uploads PDF/DOCX via a document upload endpoint
2. Document is validated (format, size, virus scan)
3. Stored in object storage with private access
4. Access to the document is controlled — only lead-accepted buyers can access seller documents
5. Documents are served with a temporary signed URL to prevent hotlinking

**Complexity:** Medium — virus scanning and access control add complexity

## Priority

Video and document support are Phase 2 features. The primary Phase 1 value is image-based listings. Document upload for professional profiles (CVs) may be prioritized earlier given its importance for the SYS_EMP use case.
