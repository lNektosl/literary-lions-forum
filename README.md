# Literary Lions Forum

This forum facilitates open discussion between members of the Literary Lions book club.

## Usage

First, clone this git repository.

To build the docker image: `docker compose build`

To run the server: `docker compose up -d`

The server will then remain running until: `docker compose down`

View command line output with `docker compose logs`, add `-n 10` to view last 10 lines or any arbitrary number.

### Technical details

The data storage of this website is handled in SQL, with various tables for different types of data.

![alt text](https://gitea.kood.tech/daniilbulatov2/literary-lions/raw/main/backend/database/ERD.png "Entity Relationship Diagram")