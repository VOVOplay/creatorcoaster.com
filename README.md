# creatorcoaster.com
A multi-purpose website for Creator Coaster built with Go, Templ and HTMX.

### Main features:
- **Wiki:** A central hub for all information surrounding Creator Coaster
- **Blog:** The outlet for announcements, explanations and our random ideas.
- **Article Sections:** A system to save bits of articles into the database and use them in the bot.
- **Variables:** Predefined variables (that can represent a channel, user or just some text) which can be used in any article on the website.
- **Resources:** A page for people to download the CC logos, banner...

### Technologies:
- `Go`: The main language used on the backend for, well, everything
- `Templ`: A Go templating library/framework. This lets me easily build dynamic HTML pages with Go-like syntax
- `HTMX`: All communication between the frontend and the backend is done with HTMX. This is mainly used in the admin panel.
- `HTML` + `CSS` + `JavaScript`: The only notable thing to mention here is that I only use JavaScript for client-side interactive elements, not for communicating with the backend.

### Project Structure
```
src
├── auth                            # Auth/Discord Login Logic
├── config                          # Configuration
│   ├── static-markdown-content     # Some static text used throughout the website
│   └── .env                        # Enviromental variables, look in DEVELOPMENT.md for more info
├── database                        # All interactions with the database
├── handlers                        # The handlers for requests
├── logging                         # Formatted logging that also sends logs to discord
├── markdown                        # Markdown -> HTML (or discord compatible markdown) generation
├── myTypes                         # Common types used in many packages
├── static                          # Statically served files
│   ├── assets                      # svgs/images
│   ├── script.js                   # All the javascript
│   └── style.css                   # All of the styling
└── views                           # All of the templ templates
```

### Development:
- If you're interested in running the code locally and modifying it, please check out [DEVELOPMENT.md](DEVELOPMENT.md).

### Contributing:
- Contributions aren't publicly open, but if you want to help me out in any way, contact me on discord (`@vovoplay`)

### License clarification:
- This project is mainly open source so people could learn from it, but you can host it yourself provided you follow the [license](LICENSE) and the clarification below:
> If you host this website, you MUST remove all mentions of Creator Coaster and all Creator Coaster branding e.g. `--cc-brand-color` in CSS. You CANNOT impersonate the website and claim to represent Creator Coaster.