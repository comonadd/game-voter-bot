## General

1. Use Go
2. Use TDD approach - first write tests (e2e for commands, and unit for isolated calculations / cases).

## Architecture

1. Store all permanent data in sqlite
2. Logs should be duplicated into a log file as well as into the terminal when running the server

## Libraries to use

1. Use fmt package for formatting strings instead of string concatenation or std sprintf()

## Information

1. Project uses direnv and autoenv has a .envrc file that runs on every entry, so sometimes when changing into the root directory, it might ask to authorize the file. Always respond with "y".

