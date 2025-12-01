# Security Policy

## Supported Versions

Security updates are provided for the latest release version only.

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |
| < Latest| :x:                |

## Reporting a Vulnerability

If you discover a security vulnerability in Gogg, please report it responsibly:

1. **DO NOT** open a public GitHub issue
2. Email the maintainers directly (see repository contact information)
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

We will respond within 48 hours and work with you to address the issue.

---

## Security Considerations

### Authentication & Authorization

**OAuth2 Implementation:**
- Gogg uses GOG.com's official OAuth2 public client credentials
- These credentials are considered "public" as per [RFC 8252](https://datatracker.ietf.org/doc/html/rfc8252#section-8.5) for native applications
- The client secret is embedded in the application (as is standard for desktop OAuth clients)
- User credentials (username/password) are ONLY sent directly to GOG.com's servers via browser automation
- Gogg never stores or transmits user passwords

**Token Storage:**
- OAuth tokens are stored locally in SQLite database: `~/.gogg/games.db` (or `$GOGG_HOME/games.db`)
- **WARNING**: Tokens are currently stored in plaintext
- **Recommendation**: Protect your `games.db` file with appropriate filesystem permissions (0600)
- **Future Enhancement**: Token encryption using OS credential managers is planned

**Token Handling:**
- Access tokens are automatically refreshed when expired
- Refresh tokens persist across sessions
- Debug logging of tokens is disabled by default (only enabled with `DEBUG_GOGG=true`)

### Download Security

**Path Traversal Protection:**
- All downloaded filenames are sanitized using `filepath.Base()` and `filepath.Clean()`
- Game/DLC titles are sanitized before use in directory paths
- Invalid filenames (`.`, `..`, `/`, empty) are rejected
- Subdirectories are validated to prevent directory traversal

**File Integrity:**
- Gogg supports hash verification (MD5, SHA1, SHA256, SHA512) via the `file hash` command
- Users should verify checksums against GOG.com's official values when available

**Download Source:**
- All downloads originate from GOG.com's official CDN servers
- HTTPS is enforced for all API and download connections
- TLS certificate verification is enabled (no `InsecureSkipVerify`)

### Network Security

**TLS/HTTPS:**
- All network communications use HTTPS
- TLS certificate verification is enabled by default
- Minimum TLS version follows Go's crypto/tls defaults (TLS 1.2+)

**Redirect Handling:**
- HTTP redirects are handled securely
- Only redirects to GOG.com domains are followed
- Redirect chains are limited by Go's HTTP client defaults

### Input Validation

**User Input:**
- Game IDs: Must be positive integers
- Thread counts: Limited to 1-20
- Platforms: Validated against whitelist (windows, mac, linux, all)
- Language codes: Validated against known GOG language codes
- Paths: Sanitized to remove dangerous characters

**API Responses:**
- All GOG API responses are validated before processing
- JSON parsing errors are handled gracefully
- Unexpected data structures are rejected

### Database Security

**SQL Injection:**
- GORM ORM is used throughout, providing parameterized queries
- No raw SQL queries with user input
- Context-aware cancellation support prevents query leaks

**Database Access:**
- SQLite database stored with 0644 permissions (readable by all users on the system)
- **Recommendation**: Manually set stricter permissions: `chmod 600 ~/.gogg/games.db`
- No network access (local file-based database)

### Code Execution

**Command Injection:**
- `exec.Command()` is used with separate arguments (not shell execution)
- No user input is passed to shell commands
- Only system utilities are executed: `explorer`, `open`, `xdg-open` (for opening folders)

**Browser Automation:**
- chromedp is used for OAuth flow only
- Browser executable path is validated against known browsers
- User credentials are sent only to GOG.com's official login page

### Build Security

**Dependencies:**
- Dependencies are managed via Go modules
- Pre-commit hooks detect accidentally committed secrets
- Regular security audits recommended: `go list -json -m all | nancy sleuth`

**Binary Distribution:**
- Official releases are built via GitHub Actions
- Multi-platform builds (Windows, macOS, Linux; AMD64, ARM64)
- **TODO**: Code signing for release binaries

### Runtime Security

**Privilege Requirements:**
- No root/administrator privileges required
- Runs with user-level permissions only
- File operations confined to user-specified download directories

**Logging:**
- Sensitive data (tokens, passwords) not logged in production mode
- Debug mode (`DEBUG_GOGG=true`) logs additional information (use cautiously)
- Logs written to stderr only (no log files by default)

---

## Best Practices for Users

1. **Protect Your Database:**
   ```bash
   chmod 600 ~/.gogg/games.db
   ```

2. **Verify Downloads:**
   ```bash
   gogg file hash <download-path> --algo=sha256
   ```

3. **Use Latest Version:**
   - Always use the latest release for security patches
   - Enable update notifications if available

4. **Secure Your System:**
   - Keep your operating system and browser updated
   - Use full-disk encryption if possible
   - Don't run Gogg on shared/untrusted systems

5. **Review Permissions:**
   - Verify downloaded files are in the expected location
   - Check that gogg doesn't have unexpected filesystem access

6. **Environment Variables:**
   - Only set `GOGG_HOME` if you need custom data location
   - Avoid running with `DEBUG_GOGG=true` in production

---

## Known Limitations

1. **Token Encryption:** Tokens stored in plaintext (OS keyring integration planned)
2. **Code Signing:** Release binaries not yet code-signed (planned)
3. **Automatic Updates:** No built-in update mechanism (manual updates required)
4. **Two-Factor Auth:** GOG 2FA may not work with headless browser automation

---

## Security Checklist for Developers

When contributing code, ensure:

- [ ] No hardcoded secrets (API keys, passwords, tokens)
- [ ] All user input is validated
- [ ] Errors don't leak sensitive information
- [ ] File paths are sanitized (`filepath.Clean`, `filepath.Base`)
- [ ] No SQL injection vulnerabilities (use GORM, not raw SQL)
- [ ] No command injection (use `exec.Command` properly)
- [ ] HTTPS enforced, no `InsecureSkipVerify`
- [ ] Context cancellation supported for long operations
- [ ] Tests cover security-critical code paths
- [ ] Logging doesn't expose credentials

---

## Dependency Security

To audit dependencies for known vulnerabilities:

```bash
# Install nancy
go install github.com/sonatype-nexus-community/nancy@latest

# Audit dependencies
go list -json -m all | nancy sleuth
```

Alternatively, use GitHub's Dependabot alerts (enabled in repository settings).

---

## License

This security policy is licensed under the same MIT license as the Gogg project.

**Last Updated:** 2025-12-01
