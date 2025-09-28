# Plan

1. Implement e2e testing framework for checking that stuff works (with external requests), i.e. "if you send this message, you will get this other message back".
- To do this, use https://github.com/jehy/telegram-test-api to set up a telegram mock server.
- Figure out how to connect Telegraf library to such server
- Create a "healthcheck" test that will do /start and then /help from the bot.
- Write in CLAUDE.md that all commands should be generally covered by such e2e tests.
2. Implement Jest testing framework for unit tests
- Write to CLAUDE.md how and where to put tests, and that all isolated functions that do non-trivial tasks should have these unit tests.
3. Write test cases:
- /start
- /game-vote
- Choose game
- See that there are more people
