# Methys Roadmap

## Active connectors (v0)

| Connector | Status | Notes |
|-----------|--------|-------|
| GitLab | ✅ Active | API token (`GITLAB_TOKEN` env var) |

## Planned connectors (untested)

Each connector was written but not validated in production.
Listed here for reference when testing capacity is available:

### Monitoring
- [ ] Datadog (`DATADOG_API_KEY` + `DATADOG_APP_KEY`)
- [ ] Grafana (`GRAFANA_TOKEN`)
- [ ] New Relic (`NEWRELIC_API_KEY`)
- [ ] Dynatrace (`DYNATRACE_TOKEN`)
- [ ] Splunk (`SPLUNK_TOKEN` + `SPLUNK_URL`)
- [ ] Sentry (`SENTRY_TOKEN`)
- [ ] ThousandEyes (`THOUSANDEYES_TOKEN`)
- [ ] Coroot (`COROOT_TOKEN` + `COROOT_URL`)

### Code
- [ ] GitHub (`GITHUB_TOKEN`, OAuth also available)
- [ ] Bitbucket (`BITBUCKET_TOKEN`)

### Communication
- [ ] Slack (`SLACK_TOKEN` + `SLACK_CLIENT_ID` + `SLACK_CLIENT_SECRET`) — result notifications
- [ ] PagerDuty (`PAGERDUTY_TOKEN`)
- [ ] Opsgenie (`OPSGENIE_TOKEN`)
- [ ] incident.io (`INCIDENTIO_TOKEN`)

### Docs & CI/CD
- [ ] Confluence (`CONFLUENCE_TOKEN` + `CONFLUENCE_CLOUD_ID`)
- [ ] Jenkins (`JENKINS_TOKEN` + `JENKINS_URL` + `JENKINS_USER`)
- [ ] Jira (`JIRA_TOKEN` + `JIRA_CLOUD_ID`)

## How to activate a connector

1. Uncomment the import in `cmd/methys/main.go`
2. Add the `register()` and `SetTokenProvider()` in `main()`
3. Add the corresponding entry in `autoSeedTokens()` if applicable via env var
4. Test with a real token
