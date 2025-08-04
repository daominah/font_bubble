# Generate image from text using bubble font

## Deployment

1. Build the binary:
   - Navigate to the `cmd/main_gen_word_bubble` directory and build the Go binary for your target OS.
   - Example for Linux:
     ```sh
     cd cmd/main_gen_word_bubble
     ./build_for_ubuntu.sh
     ```
   - The built binary will be named `main_gen_word_bubble`.

2. Prepare the web assets:
   - Copy the entire `web` directory to your server along with the binary.
   - The `web` directory contains static files required for the web interface (HTML, JS, favicon).

3. Deploy to server:
   - Upload both the binary and the `web` directory to your server.

4. Run the application:
   - Start the binary on your server. Make sure it can access the `web` directory.
   - Example:
     ```sh
     # on WinSCP terminal
     /bin/sh -c "nohup ./main_gen_word_bubble &"
     
     # or normal Linux terminal
     nohup ./main_gen_word_bubble &
     ```

5. Access the web interface:
   https://bubble.daominah.uk/
