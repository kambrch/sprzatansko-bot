# Sprzątańsko-bot

## 1. Overview

Sprzątańsko-bot is a Telegram bot used to coordinate weekly cleaning duty in Hackerspace Wrocław.

The bot reads the cleaning schedule from a shared Google Sheets document and posts reminders or notifications to a Telegram group. It also provides commands that allow users to query the current schedule.

Primary goals:

- ensure every week has assigned cleaning duty
- remind responsible members
- enforce assignment when nobody volunteers

## 2. System Architecture

### 2.1 Components

Telegram Bot
    User interface and notification channel.

Backend
    Go service implementing bot logic.

Schedule Storage
    Google Sheets document containing the duty schedule.

Configuration
    Environment variables stored in `.env`.

### 2.2 Technology Stack

Language
    Go

Telegram library
    gopkg.in/telebot.v4

Schedule source
    [Google Sheets](https://docs.google.com/spreadsheets/d/1xZsoeexoRTrjZQV1JPrLh9wI9g30YOA7fOMYBkwVOBE/edit)

Configuration storage
    `.env`

### 2.3 External Dependencies

- Telegram Bot API
- Google Sheets API (read access)

## 3. Schedule Data Model

Currently Google Sheet table - snapshot in ./HSWRO Grafik sprzątania.xlsx. Modifications of data storage format for easier parsing are possible.

## 4. Bot Functionalities

### 4.1 Weekly Reminder

Trigger

Executed automatically once per week.

Recommended time:
    Monday 09:00 local time.

Procedure

1. Determine the current ISO week.
2. Read assigned users from the schedule.
3. Post a message to the Telegram group.

Message format

```text
Cleaning duty for week YYYY-WW:
@user1 @user2
```

Edge cases

If no users are assigned:

```text
No cleaning duty assigned for this week.
Please volunteer.
```

### 4.2 Duty Query Command

Command

`/duty`

Behavior

1. Determine the current week.
2. Read assigned users from the schedule.
3. Return the result.

Example response

```text
Cleaning duty for week YYYY-WW:
@user1 @user2
```

If the week is unassigned:

```text
No cleaning duty assigned for this week.
```

### 4.3 Empty Week Detection (to be implemented)

Trigger

Executed periodically (for example once per day).

Condition

Check the week two weeks ahead of the current week.

If the field "Assigned users" is empty.

Action

Send a reminder message to the Telegram group.

Message format

```text
Cleaning duty for week YYYY-WW is still unassigned.
Please volunteer.
```

### 4.4 Duty Enforcement (to be implemented)

Trigger

Executed one week before the target week.

Condition

Target week has no assigned users.

Procedure

1. Select a member randomly from a predefined list of eligible users.
2. Assign that user to the week.
3. Notify the group.

Message format

```text
No volunteer for week YYYY-WW.

@user has been randomly assigned to cleaning duty.
```

Optional improvement

- exclude users who had duty recently

## 5. Configuration

Environment variables stored in `.env`.

Example

```env
bot_token=<telegram_token>
group_chat_id=<telegram_chat_id>
google_sheets_id=<sheet_id>
google_api_key=<api_key>
```

## 6. Future Extensions

Possible improvements:

- fairness algorithm for duty assignment
- command to volunteer for a week (`/volunteer`)
- command to swap duties between users
- statistics of completed duties
- escalation reminders if cleaning duty is not completed
