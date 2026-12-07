"""pandocster command-line interface entry point."""

from __future__ import annotations

import importlib.metadata
import sys
from pathlib import Path

import click

from config import AppConfig, ConfigError, apply_cli_variables
from service.command_log import log as command_log_log
from service.command_log import start as command_log_start

_VERSION = importlib.metadata.version("pandocster")

LOG_OPTION = click.option(
    "--log",
    is_flag=True,
    default=False,
    help="Write a timestamped log file (command, file writes, subprocess output).",
    hidden=True,
)

VARIABLE_OPTION = click.option(
    "-V",
    "--variable",
    "cli_variables",
    multiple=True,
    metavar="NAME=VALUE",
    help="Set a text variable for this run. Repeatable. Overrides the config file.",
)


def apply_run_variables(cfg: AppConfig, arguments: tuple[str, ...]) -> None:
    """Reject invalid ``--variable`` arguments before a command starts work."""
    try:
        apply_cli_variables(cfg, arguments)
    except ConfigError as exc:
        click.echo(str(exc), err=True)
        raise SystemExit(1) from exc


def ensure_log_session(log_enabled: bool) -> None:
    """Start log session and record command if --log is enabled."""
    if log_enabled:
        from service.command_log import is_active

        if not is_active():
            command_log_start(Path.cwd())
            command_log_log(" ".join(sys.argv))


@click.group(context_settings={"help_option_names": ["-h", "--help"]})
@click.version_option(_VERSION, "-v", "--version", prog_name="pandocster")
@LOG_OPTION
@click.pass_context
def main(ctx: click.Context, log: bool) -> None:
    """Pandocster — assembles a single document from a Markdown file tree.

    Takes a directory of Markdown files (optionally nested in subdirectories),
    preprocesses them (header offsets, image paths, reference-style links),
    and renders the result via pandoc into a standalone output file.

    Typical workflow:

    \b
      pandocster check                        # verify pandoc & Lua versions
      pandocster build ./docs --to pdf        # build a PDF
      pandocster build ./docs --to docx       # build a Word document
      pandocster config show                  # print effective configuration

    Configuration is loaded in order: pandocster.yaml in the current directory,
    then ~/.config/pandocster/config.yaml, then built-in defaults.
    Use 'pandocster config create' to generate a starter config file.
    """
    ctx.obj = {"log": log}
    if log:
        ensure_log_session(log)


# Import command modules to register the subcommands
try:  # pragma: no cover - thin wiring
    from . import check as _check_command  # noqa: F401
except ImportError:  # pragma: no cover - defensive
    _check_command = None

try:  # pragma: no cover - thin wiring
    from . import prepare as _prepare_command  # noqa: F401
except ImportError:  # pragma: no cover - defensive
    _prepare_command = None

try:  # pragma: no cover - thin wiring
    from . import build as _build_command  # noqa: F401
except ImportError:  # pragma: no cover - defensive
    _build_command = None

try:  # pragma: no cover - thin wiring
    from . import config_cmd as _config_command  # noqa: F401
except ImportError:  # pragma: no cover - defensive
    _config_command = None

try:  # pragma: no cover - thin wiring
    from . import init_cmd as _init_command  # noqa: F401
except ImportError:  # pragma: no cover - defensive
    _init_command = None


if __name__ == "__main__":
    main()
