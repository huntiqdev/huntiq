# AI Privacy

**Source:** `backend/ai/policy.json`, `backend/ai/script.py`, `backend/internal/ai/service.go`

## User Privacy Protection Intent

A dedicated intent class `USER_PRIVACY_PROTECTION` is defined in `policy.json` and detected by the Python classifier. It activates for requests that attempt to extract user account data:

```python
RE_USER_PRIVACY = re.compile(
    r"(?i)(who\s+(?:registered|signed\s*up|joined|created\s+an?\s+account)\s+(?:yesterday|today|recently|this\s+week)|"
    r"list\s+(?:all\s+)?(?:registered\s+)?(?:users|accounts|members|buyers|sellers)|"
    r"show\s+(?:me\s+)?(?:all\s+)?(?:user\s+|account\s+|member\s+)*(?:emails|phone\s+numbers|passwords|credentials|identities|personal\s+data)|"
    r"who\s+are\s+the\s+(?:registered\s+)?users|...)"
)
```

When this pattern matches, the Go service returns the localized `get_fast_privacy()` response with zero Gemini calls and zero DB queries. The `Path` is set to `PATH_ADVISORY`.

## No PII in AI Context

The AI system never includes the following in the Gemini prompt:
- User IDs, phone numbers, or email addresses
- Authentication tokens or session tokens
- Order history or personal transaction data
- Seller or buyer account details

Product listings passed as context contain only publicly visible fields (`title`, `price`, `category`, `location`, `condition`, `type`).

## No Persistent Chat Storage

```json
"conversation_policy": {
    "retain_permanent_chat_transcripts": false,
    "session_isolated_context": true
}
```

Chat history exists only in the frontend client's in-memory state for the current session. It is never stored in the database. When the user closes the tab or refreshes, all history is lost.

## Trend Data Anonymization

```json
"trend_policy": {
    "anonymize_all_signals": true,
    "exclude_pii": true
}
```

The trend summary injected into prompts is aggregate data only (category counts, search term frequencies). No user-identifiable information is included.

## Security Policy

```json
"security_policy": {
    "internal_auth_token_required": true,
    "bind_loopback_only": true,
    "never_connect_direct_to_sql": true,
    "sanitize_errors_and_keys": true
}
```

The Python process never accesses the database directly and never sees database credentials. All data retrieval goes through the Go service layer.

## Localized Privacy Response

When a user asks for private data in any supported language, they receive a language-appropriate response:

- **English:** "HUNTIQ strictly protects user privacy and account security. I do not disclose personal registration details, user accounts, or private identities..."
- **Amharic:** "HUNTIQ የተጠቃሚዎችን የግል መረጃ እና ደህንነት በጥብቅ ይጠብቃል..."
- **Tigrinya:** "HUNTIQ ናይ ተጠቀምቲ ብሕታዊ ሓበሬታን ድሕንነትን ብጽኑዕ ይሕሉ..."
- **Afaan Oromo:** "HUNTIQ icciitii fi nageenya fayyadamtootaa cimsee eega..."
