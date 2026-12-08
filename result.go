package main

// A successful process exit does not establish that the user's symptom is gone.
func resultMessage(id, failures int) (string, string, uintptr) {
	if failures > 0 {
		return "Needs attention", "Some checks or repairs did not complete successfully. Review the results for the next step. The problem may still be present.", 0x30
	}
	switch id {
	case 2:
		return "Connection test passed", "Internet connectivity test passed. Try your website again to confirm the problem is gone.", 0x40
	case 9:
		return "Restore point created", "A new Windows restore point was verified. Your recovery checkpoint is ready.", 0x40
	case 3:
		return "Printer service repair completed", "The printer service repair and checks completed. Try printing a test page to confirm your printer works.", 0x40
	case 1:
		return "Performance cleanup completed", "The performance checks and cleanup completed. Try using your PC again to see if it feels faster.", 0x40
	case 4:
		return "Casting checks completed", "Try connecting to your TV using Windows + K. The checks do not verify a successful TV connection.", 0x40
	default:
		return "Operation completed", "The selected operation finished without a reported command error. Review the results and check whether your original problem is gone.", 0x40
	}
}
