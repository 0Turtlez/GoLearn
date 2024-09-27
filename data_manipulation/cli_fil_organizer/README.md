Project: File Organizer CLI

    Difficulty: 5/10
    Estimated LOC: ~300-400
    Description: Write a CLI app that scans a directory and organizes files by type (e.g., images, documents) into different folders. Add an option to restore the original structure.
    Skills:
        File I/O (reading, writing, moving files)
        CLI options (flags, commands)
        Error handling and logging
    Relevance to Shellforge: This project helps with file operations and understanding how to manipulate file structures, which is crucial for handling mod installations and file caching in Shellforge.



# insert project name

## Description


## Features

## Planned Features


 ## How It works


Core Features (Must Have)
Directory Scanning
    Scan a user-specified directory to gather all files.
    Filter files based on their extensions (e.g., .jpg, .pdf, .mp3).
    Example: file-organizer --dir ./Downloads
File Type Sorting
    Automatically organize files into folders based on their extensions.
    Predefined categories like "Images" (e.g., .jpg, .png), "Documents" (e.g., .pdf, .docx), and "Music" (e.g., .mp3).
    Example: Move all .jpg files to an "Images" folder.
    Example Command: file-organizer --dir ./Downloads --sort
Restore Original Structure
    Keep a record of the original file locations.
    Provide an option to restore the directory to its initial state.
    Example Command: file-organizer --restore
CLI Interaction (Flags)
Allow users to specify the directory to organize, types of files to organize, and additional options via command-line flags.
Example Flags:
--dir <path>: Specify the directory.
--types <type>: Organize only specific file types (e.g., --types "jpg, png").
--restore: Revert the directory to its original structure.
--dry-run: Preview the changes without making them.
Error Handling and Logging
Proper error messages if the directory doesn’t exist or the user doesn’t have the required permissions.
Create a log file that tracks the files being moved, skipped, or errors encountered.
Example Log: log.txt recording all actions and errors.