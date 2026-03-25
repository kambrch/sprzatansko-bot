# Sprzątańsko-bot 

## Introduction 

This is a telegram bot, designed to help with organization of weekly cleaning routine in Hackerspace Wrocław.

## Tech stack 

    * Schedule -- Google Docs -- https://docs.google.com/spreadsheets/d/1xZsoeexoRTrjZQV1JPrLh9wI9g30YOA7fOMYBkwVOBE/edit?gid=872914799#gid=872914799
    * Backend -- Golang telebot (gopkg.in/telebot.v3)
    * Secrets -- ./.env

## Functionalities 

### Weakly reminder 

At the beginning of each week, the bot would read nicks of person that have cleaning duty in this week. Bot would send these nick to the group with short message. 

### Whose duty 

Bot would have a command to ask about whoose duty is in current week. 

### Empty week 

If bot detect that no one has assigned clean duty in a week that is two week in the future - the bot would send reminder to the group. 

### Duty enforcement 

If no one decide to assign himself to empty week - the bot would assign someone randomly with one week notice. 
