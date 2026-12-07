"""Fetch the part 1 text of an AoC puzzle into puzzle.md.

Usage: python3 -I fetch_puzzle.py <year> <day> <output-file>
"""

import sys
import urllib.request
from html.parser import HTMLParser

USER_AGENT = "aoc-2026-go-multi-agent-ai (puzzle fetcher)"
BLOCKS = {"h2", "p", "pre", "ul", "li"}


class DayDescription(HTMLParser):
    """Collects the text of the first <article class="day-desc"> as Markdown-like blocks."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.depth = 0
        self.done = False
        self.blocks = []
        self.current = []
        self.in_pre = False

    def handle_starttag(self, tag, attrs):
        if self.done:
            return
        if tag == "article" and ("class", "day-desc") in attrs and self.depth == 0:
            self.depth = 1
            return
        if self.depth == 0:
            return
        if tag == "article":
            self.depth += 1
        if tag in BLOCKS:
            self.flush()
        if tag == "pre":
            self.in_pre = True
        if tag == "li":
            self.current.append("- ")

    def handle_endtag(self, tag):
        if self.depth == 0 or self.done:
            return
        if tag == "article":
            self.depth -= 1
            if self.depth == 0:
                self.flush()
                self.done = True
            return
        if tag == "pre":
            self.blocks.append("```text\n" + "".join(self.current).rstrip("\n") + "\n```")
            self.current = []
            self.in_pre = False
        elif tag in BLOCKS:
            self.flush()

    def handle_data(self, data):
        if self.depth > 0 and not self.done:
            self.current.append(data)

    def flush(self):
        text = " ".join("".join(self.current).split())
        if text:
            self.blocks.append(text)
        self.current = []


def fetch(year, day):
    url = f"https://adventofcode.com/{year}/day/{day}"
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    with urllib.request.urlopen(request, timeout=30) as response:
        return response.read().decode("utf-8")


def to_markdown(day, html):
    parser = DayDescription()
    parser.feed(html)
    if not parser.blocks:
        sys.exit("no puzzle text found: is the day released?")
    return f"# Day {day}\n\n## Part 1\n\n" + "\n\n".join(parser.blocks) + "\n"


def main():
    year, day, output = sys.argv[1], int(sys.argv[2]), sys.argv[3]
    markdown = to_markdown(day, fetch(year, day))
    with open(output, "x", encoding="utf-8") as file:
        file.write(markdown)


if __name__ == "__main__":
    main()
