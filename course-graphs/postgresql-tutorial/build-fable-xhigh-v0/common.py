"""Shared constructors for the postgresql-tutorial-fable-xhigh-v0 course build."""

from __future__ import annotations

from typing import Any


def mc(
    pid: str,
    prompt: str,
    choices: list[tuple[str, str]],
    correct: str,
    rubric: str,
    review: bool = False,
    media: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    return {
        "id": pid,
        "type": "multiple_choice",
        "prompt": prompt.strip(),
        "choices": [{"id": cid, "text": text.strip()} for cid, text in choices],
        "correct_answer": correct,
        "rubric": rubric.strip(),
        "reserved_for_review": review,
        "media": media or [],
    }


def wr(
    pid: str,
    prompt: str,
    rubric: str,
    sample: str,
    review: bool = False,
    media: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    return {
        "id": pid,
        "type": "written",
        "prompt": prompt.strip(),
        "rubric": rubric.strip(),
        "sample_answer": sample.strip(),
        "reserved_for_review": review,
        "media": media or [],
    }


def kp(
    kp_id: str,
    title: str,
    exposition: str,
    examples: list[str],
    problems: list[dict[str, Any]],
    key_prerequisites: list[str] | None = None,
    media: list[dict[str, Any]] | None = None,
    example_media: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    stripped = [example.strip() for example in examples]
    return {
        "id": kp_id,
        "title": title,
        "exposition": exposition.strip(),
        "example": stripped[0],
        "examples": stripped,
        "problems": problems,
        "media": media or [],
        "example_media": example_media or [],
        "key_prerequisites": key_prerequisites or [],
    }


def node(
    node_id: str,
    title: str,
    summary: str,
    knowledge_points: list[dict[str, Any]],
    tags: list[str] | None = None,
    media: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    return {
        "id": node_id,
        "title": title,
        "summary": summary,
        "media": media or [],
        "knowledge_points": knowledge_points,
        "tags": tags or [],
    }
