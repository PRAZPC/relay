# GitHub Repository Settings

Workflow files define checks, but GitHub repository settings decide whether pull requests must pass them before merging. These settings require repository admin access and are not stored in this Git checkout.

## Protect `master`

In the repository settings, create a branch ruleset targeting `master` and configure:

- Require a pull request before merging.
- Require the `Go checks` and `Go dependency vulnerability scan` status checks. Select the checks from a successful workflow run so GitHub binds the exact contexts.
- Require all review conversations to be resolved.
- Block force pushes and branch deletion.
- Keep direct pushes limited to an explicit emergency/admin process.

The repository currently has a small maintainer set. Add an approval requirement when at least one person other than the PR author is available to review; GitHub does not allow authors to approve their own pull requests.

## Enable security features

- Enable Dependabot alerts and Dependabot security updates under **Settings → Code security and analysis**.
- Keep version updates weekly and grouped by ecosystem in `.github/dependabot.yml` to limit the number of open update branches.
- The CI vulnerability scan uses Google's `govulncheck` action for reachable Go vulnerabilities.

## Copilot code review

If the repository has Copilot code review access, enable it in **Settings → Copilot → Code review**. Review comments are advisory. Keep the human review and required CI checks as the merge gate. Copilot reads `.github/copilot-instructions.md` from the pull request branch when reviewing.

See [Contributing](CONTRIBUTING.md) for the project review expectations.
