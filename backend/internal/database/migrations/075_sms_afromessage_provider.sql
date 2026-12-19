-- Register the documented provider boundary without enabling it by default.
-- Credentials stay in AFROMESSAGE_* server environment variables, not JSON config.
INSERT INTO provider_configs (
    provider_kind,
    provider_code,
    provider_name,
    environment_mode,
    is_enabled,
    is_default,
    api_endpoint,
    extra_config
)
VALUES (
    'sms',
    'afromessage',
    'AfroMessage SMS API',
    'production',
    FALSE,
    FALSE,
    'https://api.afromessage.com/api/send',
    '{}'::jsonb
)
ON CONFLICT (provider_kind, provider_code) DO NOTHING;

COMMENT ON COLUMN provider_configs.secret_encrypted IS
    'Provider secrets must remain encrypted or environment sourced. AfroMessage credentials are supplied through AFROMESSAGE_* environment variables.';
