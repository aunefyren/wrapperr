# Microsoft's Playwright image (Chromium, its system libraries and fonts).
# Keep the npm package version equal to the image tag; bump both together.
FROM mcr.microsoft.com/playwright:v1.66.0-noble
RUN npm install -g playwright@1.65.2 && npm cache clean --force
ENV NODE_PATH=/usr/lib/node_modules \
    HOME=/tmp
WORKDIR /ui
ENTRYPOINT ["node", "/ui/ui.js"]
