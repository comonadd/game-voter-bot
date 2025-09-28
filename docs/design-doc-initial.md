# Telegram Game Session Bot - Design Document

## Overview

A Telegram bot designed to help groups organize gaming sessions through a collaborative voting system. The bot enables group members to propose games and time slots, vote on preferences, and automatically detect when consensus is reached.

## Core Requirements

### Functional Requirements
- **FR1:** Bot responds to `/game-vote` command to initiate voting sessions
- **FR2:** Users can add games and time slots during voting
- **FR3:** Users can vote for multiple games and time slots
- **FR4:** Bot detects consensus when ≥2 users agree on same game + time slot
- **FR5:** Bot displays voting results and consensus status
- **FR6:** Bot reminds non-voters to participate
- **FR7:** Bot highlights users who haven't voted

### Non-Functional Requirements
- **NFR1:** Bot must handle concurrent voting sessions in different chats
- **NFR2:** Voting data persists during bot restarts
- **NFR3:** Response time < 2 seconds for user interactions
- **NFR4:** Support groups up to 50 members

## System Architecture

### Technology Stack
- **Runtime:** Node.js
- **Bot Framework:** node-telegram-bot-api or Telegraf
- **Database:** SQLite (development) / PostgreSQL (production)
- **Deployment:** Docker container
- **Hosting:** VPS or cloud platform (Railway, Heroku, etc.)

### Data Models

```sql
-- Voting Sessions
CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    creator_id BIGINT NOT NULL,
    status ENUM('active', 'ended') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    ended_at TIMESTAMP NULL
);

-- Games proposed in sessions
CREATE TABLE games (
    id SERIAL PRIMARY KEY,
    session_id UUID REFERENCES sessions(id),
    name VARCHAR(100) NOT NULL,
    proposed_by BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Time slots proposed in sessions
CREATE TABLE time_slots (
    id SERIAL PRIMARY KEY,
    session_id UUID REFERENCES sessions(id),
    time_text VARCHAR(50) NOT NULL,
    proposed_by BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- User votes for games
CREATE TABLE game_votes (
    id SERIAL PRIMARY KEY,
    game_id INTEGER REFERENCES games(id),
    user_id BIGINT NOT NULL,
    voted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(game_id, user_id)
);

-- User votes for time slots
CREATE TABLE time_votes (
    id SERIAL PRIMARY KEY,
    time_slot_id INTEGER REFERENCES time_slots(id),
    user_id BIGINT NOT NULL,
    voted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(time_slot_id, user_id)
);

-- Track session participants
CREATE TABLE participants (
    session_id UUID REFERENCES sessions(id),
    user_id BIGINT NOT NULL,
    username VARCHAR(100),
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(session_id, user_id)
);
```

### Core Components

#### 1. Session Manager
```javascript
class SessionManager {
    async createSession(chatId, creatorId)
    async getActiveSession(chatId)
    async endSession(sessionId)
    async addParticipant(sessionId, userId, username)
}
```

#### 2. Voting Manager  
```javascript
class VotingManager {
    async addGame(sessionId, gameName, proposedBy)
    async addTimeSlot(sessionId, timeText, proposedBy)
    async voteForGame(gameId, userId)
    async voteForTimeSlot(timeSlotId, userId)
    async removeVote(voteType, itemId, userId)
}
```

#### 3. Consensus Detector
```javascript
class ConsensusDetector {
    async findConsensus(sessionId)
    async checkForNewConsensus(sessionId)
    formatConsensusResults(consensusItems)
}
```

#### 4. Message Builder
```javascript
class MessageBuilder {
    buildInitialMessage()
    buildVotingStatusMessage(sessionData)
    buildConsensusMessage(consensusData)
    buildReminderMessage(nonVoters)
}
```

## User Interface Design

### Command Flow

```
/game-vote
    ↓
[Initial Message with Buttons]
    ├── ➕ Add Game → [Text Input Dialog]
    ├── 🕐 Add Time Slot → [Text Input Dialog]  
    ├── 📊 View Status → [Status Update]
    └── ✅ End Voting → [Confirmation + Results]
```

### Message Templates

#### Initial Voting Message
```
🎮 GAME SESSION VOTING

📝 How it works:
• Add games and time slots using buttons below
• Vote for your preferred options
• Consensus = 2+ people agree on same game + time

Current participants: 0
Status: 🟡 No consensus yet

[➕ Add Game] [🕐 Add Time Slot]
[📊 View Status] [✅ End Voting]
```

#### Active Voting Status
```
🎮 GAME SESSION VOTING

🎯 Games:
• Among Us (👥 @alice, @bob - 2 votes) [Vote]
• Valorant (👥 @charlie - 1 vote) [Vote]

🕐 Time Slots:
• 7-9 PM (👥 @alice, @charlie - 2 votes) [Vote]  
• 8-10 PM (👥 @bob - 1 vote) [Vote]

✅ CONSENSUS FOUND:
🏆 Among Us at 7-9 PM → @alice + 1 more needed

❌ Haven't voted: @dave, @eve

[➕ Add Game] [🕐 Add Time Slot] [✅ End Voting]
```

#### Final Results
```
🏆 CONSENSUS REACHED!

🎮 Agreed Sessions:
• Among Us at 7-9 PM
  👥 Players: @alice, @bob, @charlie (3 people)

📊 Other combinations:
• Valorant at 8-10 PM  
  👥 Players: @bob, @dave (2 people)

❌ Didn't participate: @eve

Session ended by @alice
```

## Implementation Plan

### Phase 1: Core MVP (Week 1-2)
**Goal:** Basic voting functionality

**Tasks:**
1. **Environment Setup**
   - Initialize Node.js project with TypeScript
   - Set up bot token and webhook/polling
   - Configure SQLite database
   - Create basic project structure

2. **Database Layer**
   - Implement database models and migrations
   - Create data access layer (repositories)
   - Add connection management

3. **Core Commands**
   - Implement `/game-vote` command handler
   - Create session initialization logic
   - Build basic message templates

4. **Basic Voting**
   - Add simple text-based game/time submission
   - Implement vote tracking
   - Create basic status display

**Deliverables:**
- Working bot that can start sessions
- Users can add games/times via text commands
- Basic vote counting
- Simple status messages

### Phase 2: Interactive UI (Week 3-4)
**Goal:** Rich inline keyboard interface

**Tasks:**
1. **Inline Keyboards**
   - Design callback data structure
   - Implement dynamic button generation
   - Add vote/unvote functionality

2. **Real-time Updates**
   - Update message content on vote changes
   - Handle concurrent user interactions
   - Add loading states and error handling

3. **Input Dialogs**
   - Implement game addition via inline queries
   - Add time slot input validation
   - Create confirmation workflows

4. **Message Management**
   - Auto-update voting messages
   - Handle message editing limits
   - Implement message cleanup

**Deliverables:**
- Full interactive interface with buttons
- Real-time vote updates
- Smooth user experience for adding items

### Phase 3: Consensus & Intelligence (Week 5-6)
**Goal:** Smart consensus detection and user guidance

**Tasks:**
1. **Consensus Logic**
   - Implement consensus detection algorithm
   - Add real-time consensus monitoring
   - Create consensus notification system

2. **User Reminders**
   - Track non-voting participants
   - Implement reminder scheduling
   - Add configurable reminder intervals

3. **Advanced Features**
   - Vote change handling
   - Duplicate game/time prevention
   - Admin controls (delete inappropriate content)

4. **Status Intelligence**
   - Smart status messages
   - Progress indicators
   - Voting completion suggestions

**Deliverables:**
- Automatic consensus detection
- User reminder system
- Intelligent voting guidance

### Phase 4: Polish & Production (Week 7-8)
**Goal:** Production-ready bot with enhanced features

**Tasks:**
1. **Production Setup**
   - Switch to PostgreSQL
   - Add proper logging and monitoring
   - Implement error tracking
   - Set up deployment pipeline

2. **Performance Optimization**
   - Database query optimization
   - Message update throttling
   - Memory usage optimization
   - Rate limiting implementation

3. **Enhanced UX**
   - Better error messages
   - Input validation and sanitization
   - Accessibility improvements
   - Mobile-friendly layouts

4. **Admin Features**
   - Session management commands
   - Moderation capabilities
   - Usage analytics
   - Configuration options

**Deliverables:**
- Production-deployed bot
- Admin dashboard/commands
- Performance monitoring
- Documentation

## Technical Considerations

### Error Handling
- **Network Issues:** Retry logic with exponential backoff
- **Database Errors:** Transaction rollback and user notification
- **Rate Limits:** Queue management and user feedback
- **Invalid Input:** Validation with helpful error messages

### Security
- **Input Sanitization:** Prevent SQL injection and XSS
- **Rate Limiting:** Prevent spam and abuse
- **Admin Verification:** Secure admin-only commands
- **Data Privacy:** Minimal data collection and retention

### Scalability
- **Database Indexing:** Optimize common queries
- **Connection Pooling:** Efficient database connections
- **Caching:** Session data caching for frequent access
- **Horizontal Scaling:** Design for multiple bot instances

### Monitoring
- **Health Checks:** Bot uptime and responsiveness
- **Usage Metrics:** Command usage and session statistics  
- **Error Tracking:** Automated error reporting
- **Performance Monitoring:** Response time and resource usage

## Success Metrics

### User Engagement
- **Sessions per week:** Target 10+ active sessions
- **Participation rate:** >80% of group members vote
- **Session completion:** >70% reach consensus
- **User retention:** Users return for multiple sessions

### Technical Performance
- **Uptime:** >99% availability
- **Response time:** <2s for all interactions
- **Error rate:** <1% of user interactions fail
- **Consensus accuracy:** 100% correct detection

## Risk Mitigation

### Technical Risks
- **Bot API Changes:** Stay updated with Telegram Bot API
- **Database Failures:** Implement backup and recovery
- **Scale Issues:** Monitor usage and optimize proactively
- **Security Vulnerabilities:** Regular security audits

### User Experience Risks
- **Confusion:** Clear documentation and help commands
- **Spam/Abuse:** Moderation tools and rate limiting
- **Inactive Sessions:** Auto-cleanup and reminders
- **Privacy Concerns:** Transparent data handling

## Future Enhancements

### Phase 5: Advanced Features
- **Recurring Sessions:** Weekly/monthly automatic voting
- **Game Library:** Popular game suggestions and search
- **Calendar Integration:** Export results to calendar apps
- **Statistics:** Personal and group gaming analytics

### Phase 6: Community Features
- **Multi-group Support:** Cross-group session coordination
- **Game Reviews:** Post-session feedback and ratings
- **Achievement System:** Gaming session milestones
- **Social Features:** Friend suggestions and group discovery