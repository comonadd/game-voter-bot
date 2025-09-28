## General

1. Use Go

## Testing

1. All new bot commands should be covered by e2e tests in `tests/e2e/`
2. Use the TelegramTestHelper class for setting up mock Telegram server and bot interactions
3. E2e tests should verify both positive and negative scenarios (valid/invalid inputs, group vs private chat restrictions)
5. Each test should be isolated - create fresh bot instance and clean up after each test

## Information

1. Project uses direnv and autoenv has a .envrc file that runs on every entry, so sometimes when changing into the root directory, it might ask to authorize the file. Always respond with "y".

