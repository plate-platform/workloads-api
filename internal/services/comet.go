package services

// JS_INJECT_MARKERS finds interactive elements and assigns unique IDs
// Supports Shadow DOM and Re-scanning (handling dynamic content)
const JS_INJECT_MARKERS = `
(function() {
	// Initialize global counter if not exists to ensure stable IDs across re-scans
	if (!window.COMET_COUNTER) window.COMET_COUNTER = 1;

	const interactiveQuery = "a, button, input, textarea, select, [role='button'], [role='link'], [tabindex]:not([tabindex='-1'])";

	function isVisible(el) {
		const rect = el.getBoundingClientRect();
		return rect.width > 0 && rect.height > 0 && 
			   window.getComputedStyle(el).visibility !== 'hidden' &&
			   window.getComputedStyle(el).display !== 'none';
	}

	function processNode(root) {
		// 1. Identify interactive elements in this root
		const elements = root.querySelectorAll(interactiveQuery);
		
		elements.forEach(el => {
			if (!isVisible(el)) return;
			// Skip if already marked (preserve existing IDs)
			if (el.hasAttribute('data-comet-id')) return;

			const id = window.COMET_COUNTER++;
			el.setAttribute('data-comet-id', id.toString());
			el.setAttribute('data-comet-marker', id.toString()); 
		});

		// 2. Deep recursion into Shadow Roots
		const allNodes = root.querySelectorAll('*');
		allNodes.forEach(node => {
			if (node.shadowRoot) {
				processNode(node.shadowRoot);
			}
		});
	}

	processNode(document);
	
	console.log("Comet markers total:", window.COMET_COUNTER - 1);
	return window.COMET_COUNTER - 1;
})()
`

// JS_EXTRACT_TREE returns a simplified JSON tree of the marked elements
// Supports Shadow DOM extraction
const JS_EXTRACT_TREE = `
(function() {
	const tree = [];

	function collectMarked(root) {
		// 1. Collect from this root
		const elements = root.querySelectorAll('[data-comet-id]');
		elements.forEach(el => {
			const id = el.getAttribute('data-comet-id');
			
			// Get text content (clean)
			let text = el.innerText || el.textContent || el.value || el.placeholder || "";
			text = text.replace(/\s+/g, ' ').trim().slice(0, 100); // Limit length

			// Get useful attributes
			const role = el.getAttribute('role') || el.tagName.toLowerCase();
			const ariaLabel = el.getAttribute('aria-label') || "";
			const name = el.getAttribute('name') || "";
			
			// Filter noise (empty non-inputs)
			if (!text && !ariaLabel && !name && role !== 'input' && role !== 'select') return;

			tree.push({
				id: id,
				tag: el.tagName.toLowerCase(),
				role: role,
				text: text,
				label: ariaLabel || name
			});
		});

		// 2. Recurse into Shadow Roots to find their marked elements
		const allNodes = root.querySelectorAll('*');
		allNodes.forEach(node => {
			if (node.shadowRoot) {
				collectMarked(node.shadowRoot);
			}
		});
	}

	collectMarked(document);
	return JSON.stringify(tree);
})()
`
