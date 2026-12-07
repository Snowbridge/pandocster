from __future__ import annotations

from pathlib import Path
from typing import Any, Callable

import pytest
from click.testing import CliRunner

from cli.entrypoint import main
from config.schema import AppConfig, PandocConfig
from service.commands.build import BuildError, run_build


def _completed(args: Any, returncode: int = 0) -> Any:
    class _Result:
        def __init__(self, a: Any, code: int) -> None:
            self.args = a
            self.returncode = code
            self.stdout = ""
            self.stderr = ""

    return _Result(args, returncode)


def test_run_build_invokes_pandoc_with_expected_args(
    tmp_path: Path, monkeypatch: object, write_file: Callable
) -> None:
    monkeypatch.chdir(tmp_path)
    src = tmp_path / "src"
    build = tmp_path / "build"

    write_file(src / "md" / "01-one" / "_index.md", "# One\n")
    write_file(src / "md" / "01-one" / "chapter1.md", "# Chapter 1\n")

    # Create a dummy resources directory that prepare would normally create.
    (build / "resources").mkdir(parents=True, exist_ok=True)

    captured_args: Any = None

    def runner(args: Any, *, cwd: Any = None) -> Any:
        nonlocal captured_args
        captured_args = list(args)
        return _completed(args)

    output_path = run_build(
        src=src,
        build=build,
        to_format="docx",
        file_name="book",
        preserve_build=True,
        runner=runner,
    )

    # Output file is created in the current working directory (tmp_path).
    assert output_path == Path.cwd() / "book.docx"
    assert captured_args is not None

    # First argument should be the pandoc executable.
    assert captured_args[0] == "pandoc"

    # Output option must target the resolved output path.
    assert f"--output={output_path}" in captured_args

    # Format option must be passed through.
    assert "--to=docx" in captured_args

    # Lua filters must be present; order follows default pandoc.filters.
    filter_args = [arg for arg in captured_args if arg.startswith("--lua-filter=")]
    filter_names = [Path(arg.split("=", 1)[1]).name for arg in filter_args]
    assert filter_names == [
        "header_offset.lua",
        "link_anchors.lua",
        "absorb_nonvisual_paragraphs.lua",
        "newpage.lua",
    ]


def test_run_build_resolves_relative_lua_filters(
    tmp_path: Path, monkeypatch: object, write_file: Callable
) -> None:
    monkeypatch.chdir(tmp_path)
    src = tmp_path / "src"
    build = tmp_path / "build"
    write_file(src / "chapter.md", "# One\n")
    write_file(tmp_path / ".filters" / "custom.lua", "-- custom filter\n")

    captured_args: Any = None

    def runner(args: Any, *, cwd: Any = None) -> Any:
        nonlocal captured_args
        captured_args = list(args)
        return _completed(args)

    config = AppConfig(
        pandoc=PandocConfig(
            bin="pandoc",
            filters=[".filters/custom.lua"],
            metadata={},
            options=[],
        )
    )

    run_build(
        src=src,
        build=build,
        to_format="docx",
        file_name="book",
        preserve_build=True,
        runner=runner,
        config=config,
    )

    assert captured_args is not None
    filter_args = [arg for arg in captured_args if arg.startswith("--lua-filter=")]
    expected = (tmp_path / ".filters" / "custom.lua").resolve()
    assert filter_args == [f"--lua-filter={expected}"]


def test_run_build_raises_when_src_equals_build(
    tmp_path: Path, write_file: Callable
) -> None:
    src = tmp_path / "tree"
    write_file(src / "doc.md", "# Doc\n")

    try:
        run_build(
            src=src,
            build=src,
            to_format="docx",
            file_name="doc",
            preserve_build=True,
        )
    except BuildError as exc:
        assert "Source and build directories must not be the same" in str(exc)
    else:  # pragma: no cover - defensive
        assert False, "Expected BuildError to be raised"


def test_run_build_removes_build_when_not_preserved(
    tmp_path: Path, write_file: Callable
) -> None:
    src = tmp_path / "src"
    build = tmp_path / "build"

    write_file(src / "md" / "_index.md", "# One\n")
    (build / "resources").mkdir(parents=True, exist_ok=True)

    def runner(args: Any, *, cwd: Any = None) -> Any:
        return _completed(args)

    run_build(
        src=src,
        build=build,
        to_format="docx",
        file_name="book",
        preserve_build=False,
        runner=runner,
    )

    assert not build.exists()


def test_cli_build_smoke(
    tmp_path: Path, monkeypatch: object, write_file: Callable
) -> None:
    monkeypatch.chdir(tmp_path)
    src = tmp_path / "src"
    build = tmp_path / "build"

    write_file(src / "md" / "_index.md", "# One\n")

    runner = CliRunner()
    result = runner.invoke(
        main,
        [
            "build",
            str(src),
            str(build),
            "--to",
            "docx",
            "--file-name",
            "book",
            "--preserve-build",
        ],
    )

    # We cannot guarantee pandoc is installed in the test environment,
    # but the command must produce some output (either success or error).
    assert result.output.strip() != ""


def test_cli_build_passes_variable_into_run(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.chdir(tmp_path)
    src = tmp_path / "src"
    src.mkdir()
    captured: dict[str, AppConfig] = {}

    def fake_run_build(**kwargs: Any) -> Path:
        captured["config"] = kwargs["config"]
        return tmp_path / "out.html"

    monkeypatch.setattr("cli.build.run_build", fake_run_build)

    result = CliRunner().invoke(
        main,
        [
            "build",
            str(src),
            str(tmp_path / "build"),
            "--to",
            "html",
            "-V",
            "count=01",
        ],
    )

    assert result.exit_code == 0
    assert captured["config"].variables is not None
    assert captured["config"].variables["count"] == "01"


def test_cli_build_prepared_with_variable_does_not_run(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.chdir(tmp_path)

    def fake_run_build(**kwargs: Any) -> Path:
        raise AssertionError("run_build should not be called")

    monkeypatch.setattr("cli.build.run_build", fake_run_build)
    src = tmp_path / "src"
    src.mkdir()

    result = CliRunner().invoke(
        main,
        [
            "build",
            str(src),
            str(tmp_path / "build"),
            "--to",
            "html",
            "--prepared",
            "-V",
            "name=value",
        ],
    )

    assert result.exit_code == 1
    assert "preparation was skipped" in result.output


def test_cli_build_prepared_rejects_bad_variable_first(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.chdir(tmp_path)

    def fake_run_build(**kwargs: Any) -> Path:
        raise AssertionError("run_build should not be called")

    monkeypatch.setattr("cli.build.run_build", fake_run_build)

    result = CliRunner().invoke(
        main,
        [
            "build",
            str(tmp_path / "src"),
            str(tmp_path / "build"),
            "--to",
            "html",
            "--prepared",
            "-V",
            "novalue",
        ],
    )

    assert result.exit_code == 1
    assert "expected NAME=VALUE" in result.output
    assert "novalue" in result.output
    assert "preparation was skipped" not in result.output
