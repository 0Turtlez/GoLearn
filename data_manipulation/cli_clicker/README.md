# Command Line Clicker in GOlang

## Description

This project is based on the many other attempts at making a cli clicker in python. You simply press **ENTER** key to rack up score

## Features
 - Load a saved score from a JSON file (`data.json`)
 - Save a score to a JSON file (`data.json`)
 - Clear console for a cleaner experience during gameplay
 - Increment the score as the **ENTER** key is pressed

## Planned Features
 - Add a shop feature where you are able to purchase power ups and upgrade for imporved score increases
 - Decorated CLI 

 ## How It works
 - The game attempts to load a score from (`data.json`)
    - If the file exists and has a valid JSON, the saved score is loaded
    - If no saved data is found, the score is intialized as 0
 - As the game runs the score increase by one everytime the player presses **ENTER**
 - The game ends when the player types `exit` At that point which the score is saved to (`data.json`)