document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('uploadForm');
    const fileInput = document.getElementById('fileInput');
    const chooseBtn = document.getElementById('chooseBtn');
    const dropZone = document.getElementById('dropZone');
    const previewContainer = document.getElementById('previewContainer');
    const previewImage = document.getElementById('previewImage');
    const clearBtn = document.getElementById('clearBtn');
    const convertBtn = document.getElementById('convertBtn');
    const statusContainer = document.getElementById('statusContainer');
    const loadingSpinner = document.getElementById('loadingSpinner');
    const successMessage = document.getElementById('successMessage');
    const errorMessage = document.getElementById('errorMessage');
    const errorText = document.getElementById('errorText');
    const downloadContainer = document.getElementById('downloadContainer');
    const downloadLink = document.getElementById('downloadLink');
    const resetBtn = document.getElementById('resetBtn');

    // Choose file button click
    chooseBtn.addEventListener('click', () => {
        fileInput.click();
    });

    // File input change
    fileInput.addEventListener('change', handleFileSelect);

    // Drag and drop events
    dropZone.addEventListener('dragover', (e) => {
        e.preventDefault();
        dropZone.classList.add('drag-over');
    });

    dropZone.addEventListener('dragleave', () => {
        dropZone.classList.remove('drag-over');
    });

    dropZone.addEventListener('drop', (e) => {
        e.preventDefault();
        dropZone.classList.remove('drag-over');
        
        const files = e.dataTransfer.files;
        if (files.length > 0) {
            fileInput.files = files;
            handleFileSelect();
        }
    });

    // Make dropZone clickable for file selection
    dropZone.addEventListener('click', () => {
        fileInput.click();
    });

    // Clear button
    clearBtn.addEventListener('click', (e) => {
        e.preventDefault();
        fileInput.value = '';
        previewContainer.style.display = 'none';
        convertBtn.disabled = true;
        statusContainer.style.display = 'none';
        resetBtn.style.display = 'none';
    });

    // Form submission
    form.addEventListener('submit', handleFormSubmit);

    // Reset button
    resetBtn.addEventListener('click', (e) => {
        e.preventDefault();
        fileInput.value = '';
        previewContainer.style.display = 'none';
        convertBtn.disabled = true;
        statusContainer.style.display = 'none';
        resetBtn.style.display = 'none';
        loadingSpinner.style.display = 'none';
        successMessage.style.display = 'none';
        errorMessage.style.display = 'none';
        downloadContainer.style.display = 'none';
    });

    /**
     * Handle file selection from input or drag-drop
     */
    function handleFileSelect() {
        const files = fileInput.files;
        if (files.length === 0) return;

        const file = files[0];

        // Validate file type
        const validTypes = ['image/jpeg'];
        const validExtensions = ['.jpg', '.jpeg'];
        const fileExtension = '.' + file.name.split('.').pop().toLowerCase();

        if (!validTypes.includes(file.type) && !validExtensions.includes(fileExtension)) {
            showError('Invalid file type. Please select a JPEG image (.jpg or .jpeg).');
            fileInput.value = '';
            return;
        }

        // Validate file size (10MB max)
        const maxSize = 10 * 1024 * 1024;
        if (file.size > maxSize) {
            showError('File is too large. Maximum size is 10MB.');
            fileInput.value = '';
            return;
        }

        // Show preview
        const reader = new FileReader();
        reader.onload = (e) => {
            previewImage.src = e.target.result;
            previewContainer.style.display = 'block';
            convertBtn.disabled = false;
            statusContainer.style.display = 'none';
            resetBtn.style.display = 'none';
        };
        reader.readAsDataURL(file);
    }

    /**
     * Handle form submission for conversion
     */
    async function handleFormSubmit(e) {
        e.preventDefault();

        if (!fileInput.files.length) {
            showError('Please select a file.');
            return;
        }

        // Show loading state
        statusContainer.style.display = 'block';
        loadingSpinner.style.display = 'block';
        successMessage.style.display = 'none';
        errorMessage.style.display = 'none';
        downloadContainer.style.display = 'none';
        resetBtn.style.display = 'none';
        convertBtn.disabled = true;

        try {
            // Create FormData
            const formData = new FormData();
            formData.append('image', fileInput.files[0]);

            // Send request
            const response = await fetch('/convert', {
                method: 'POST',
                body: formData
            });

            if (!response.ok) {
                const data = await response.json();
                throw new Error(data.error || `HTTP error! status: ${response.status}`);
            }

            // Get the GLTF file
            const blob = await response.blob();

            // Show success message
            loadingSpinner.style.display = 'none';
            successMessage.style.display = 'flex';
            downloadContainer.style.display = 'block';
            resetBtn.style.display = 'block';

            // Create download link
            const url = URL.createObjectURL(blob);
            downloadLink.href = url;
            downloadLink.download = 'model.gltf';

            // Auto-trigger download after a short delay for better UX
            setTimeout(() => {
                downloadLink.click();
            }, 500);

        } catch (error) {
            console.error('Error:', error);
            loadingSpinner.style.display = 'none';
            errorMessage.style.display = 'flex';
            errorText.textContent = error.message || 'An error occurred during conversion. Please try again.';
            resetBtn.style.display = 'block';
        }

        convertBtn.disabled = false;
    }

    /**
     * Show error message
     */
    function showError(message) {
        statusContainer.style.display = 'block';
        loadingSpinner.style.display = 'none';
        successMessage.style.display = 'none';
        errorMessage.style.display = 'flex';
        errorText.textContent = message;
        downloadContainer.style.display = 'none';
        resetBtn.style.display = 'block';
    }
});
