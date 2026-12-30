package UC05Trace {
        private import SysengUC05Workflow::*;
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import SysengUC05Evidence::*;
        private import SysengWorkflowContracts::SourceFile;
        action exercise {
    out attribute returnedFiles0 : String[*];
out attribute remainingImplementation0 : String[*];
out attribute affectedParts0 : String[*];
out attribute unresolvedDependencies0 : String[*];
out attribute blockers0 : String[*];
out attribute replyLanguage0 : String[*];
out attribute incomplete0 : Boolean;
out attribute hasReply0 : Boolean;
out attribute executionFault0 : String[*];
out attribute artifactPaths0 : String[*] ordered;
out attribute artifactContents0 : String[*] ordered;
out attribute returnedFiles1 : String[*];
out attribute remainingImplementation1 : String[*];
out attribute affectedParts1 : String[*];
out attribute unresolvedDependencies1 : String[*];
out attribute blockers1 : String[*];
out attribute replyLanguage1 : String[*];
out attribute incomplete1 : Boolean;
out attribute hasReply1 : Boolean;
out attribute executionFault1 : String[*];
out attribute artifactPaths1 : String[*] ordered;
out attribute artifactContents1 : String[*] ordered;
out attribute returnedFiles2 : String[*];
out attribute remainingImplementation2 : String[*];
out attribute affectedParts2 : String[*];
out attribute unresolvedDependencies2 : String[*];
out attribute blockers2 : String[*];
out attribute replyLanguage2 : String[*];
out attribute incomplete2 : Boolean;
out attribute hasReply2 : Boolean;
out attribute executionFault2 : String[*];
out attribute artifactPaths2 : String[*] ordered;
out attribute artifactContents2 : String[*] ordered;
out attribute returnedFiles3 : String[*];
out attribute remainingImplementation3 : String[*];
out attribute affectedParts3 : String[*];
out attribute unresolvedDependencies3 : String[*];
out attribute blockers3 : String[*];
out attribute replyLanguage3 : String[*];
out attribute incomplete3 : Boolean;
out attribute hasReply3 : Boolean;
out attribute executionFault3 : String[*];
out attribute artifactPaths3 : String[*] ordered;
out attribute artifactContents3 : String[*] ordered;
out attribute returnedFiles4 : String[*];
out attribute remainingImplementation4 : String[*];
out attribute affectedParts4 : String[*];
out attribute unresolvedDependencies4 : String[*];
out attribute blockers4 : String[*];
out attribute replyLanguage4 : String[*];
out attribute incomplete4 : Boolean;
out attribute hasReply4 : Boolean;
out attribute executionFault4 : String[*];
out attribute artifactPaths4 : String[*] ordered;
out attribute artifactContents4 : String[*] ordered;
out attribute returnedFiles5 : String[*];
out attribute remainingImplementation5 : String[*];
out attribute affectedParts5 : String[*];
out attribute unresolvedDependencies5 : String[*];
out attribute blockers5 : String[*];
out attribute replyLanguage5 : String[*];
out attribute incomplete5 : Boolean;
out attribute hasReply5 : Boolean;
out attribute executionFault5 : String[*];
out attribute artifactPaths5 : String[*] ordered;
out attribute artifactContents5 : String[*] ordered;
out attribute returnedFiles6 : String[*];
out attribute remainingImplementation6 : String[*];
out attribute affectedParts6 : String[*];
out attribute unresolvedDependencies6 : String[*];
out attribute blockers6 : String[*];
out attribute replyLanguage6 : String[*];
out attribute incomplete6 : Boolean;
out attribute hasReply6 : Boolean;
out attribute executionFault6 : String[*];
out attribute artifactPaths6 : String[*] ordered;
out attribute artifactContents6 : String[*] ordered;
out attribute returnedFiles7 : String[*];
out attribute remainingImplementation7 : String[*];
out attribute affectedParts7 : String[*];
out attribute unresolvedDependencies7 : String[*];
out attribute blockers7 : String[*];
out attribute replyLanguage7 : String[*];
out attribute incomplete7 : Boolean;
out attribute hasReply7 : Boolean;
out attribute executionFault7 : String[*];
out attribute artifactPaths7 : String[*] ordered;
out attribute artifactContents7 : String[*] ordered;
out attribute returnedFiles8 : String[*];
out attribute remainingImplementation8 : String[*];
out attribute affectedParts8 : String[*];
out attribute unresolvedDependencies8 : String[*];
out attribute blockers8 : String[*];
out attribute replyLanguage8 : String[*];
out attribute incomplete8 : Boolean;
out attribute hasReply8 : Boolean;
out attribute executionFault8 : String[*];
out attribute artifactPaths8 : String[*] ordered;
out attribute artifactContents8 : String[*] ordered;
out attribute returnedFiles9 : String[*];
out attribute remainingImplementation9 : String[*];
out attribute affectedParts9 : String[*];
out attribute unresolvedDependencies9 : String[*];
out attribute blockers9 : String[*];
out attribute replyLanguage9 : String[*];
out attribute incomplete9 : Boolean;
out attribute hasReply9 : Boolean;
out attribute executionFault9 : String[*];
out attribute artifactPaths9 : String[*] ordered;
out attribute artifactContents9 : String[*] ordered;
out attribute returnedFiles10 : String[*];
out attribute remainingImplementation10 : String[*];
out attribute affectedParts10 : String[*];
out attribute unresolvedDependencies10 : String[*];
out attribute blockers10 : String[*];
out attribute replyLanguage10 : String[*];
out attribute incomplete10 : Boolean;
out attribute hasReply10 : Boolean;
out attribute executionFault10 : String[*];
out attribute artifactPaths10 : String[*] ordered;
out attribute artifactContents10 : String[*] ordered;
out attribute returnedFiles11 : String[*];
out attribute remainingImplementation11 : String[*];
out attribute affectedParts11 : String[*];
out attribute unresolvedDependencies11 : String[*];
out attribute blockers11 : String[*];
out attribute replyLanguage11 : String[*];
out attribute incomplete11 : Boolean;
out attribute hasReply11 : Boolean;
out attribute executionFault11 : String[*];
out attribute artifactPaths11 : String[*] ordered;
out attribute artifactContents11 : String[*] ordered;
out attribute returnedFiles12 : String[*];
out attribute remainingImplementation12 : String[*];
out attribute affectedParts12 : String[*];
out attribute unresolvedDependencies12 : String[*];
out attribute blockers12 : String[*];
out attribute replyLanguage12 : String[*];
out attribute incomplete12 : Boolean;
out attribute hasReply12 : Boolean;
out attribute executionFault12 : String[*];
out attribute artifactPaths12 : String[*] ordered;
out attribute artifactContents12 : String[*] ordered;
first start;
then action call0 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = false,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Dependent", behaviourAndDependenciesSpecified = false, fullFileKeys = (), fallbackFileKeys = (), missingDependencies = ("Protocol"))));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect0 { assign returnedFiles0 := if call0.reply->notEmpty() ? call0.reply.returnedFiles else (); assign remainingImplementation0 := if call0.reply->notEmpty() ? call0.reply.remainingImplementation else (); assign affectedParts0 := if call0.reply->notEmpty() ? call0.reply.affectedParts else (); assign unresolvedDependencies0 := if call0.reply->notEmpty() ? call0.reply.unresolvedDependencies else (); assign blockers0 := if call0.reply->notEmpty() ? call0.reply.blockers else (); assign replyLanguage0 := if call0.reply->notEmpty() ? call0.reply.replyLanguage else (); assign incomplete0 := if call0.reply->notEmpty() ? call0.reply.incomplete else false; assign hasReply0 := call0.reply->notEmpty(); assign executionFault0 := call0.executionFault; assign artifactPaths0 := call0.files.path; assign artifactContents0 := call0.files.contents; }
then action call1 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ()), new PartEvidence(partName = "Adapter", behaviourAndDependenciesSpecified = false, fullFileKeys = (), fallbackFileKeys = ("adapter.h"), missingDependencies = ("Service"))));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"), new SourceFile(path = "core.h", contents = "int ready(void);\n"), new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect1 { assign returnedFiles1 := if call1.reply->notEmpty() ? call1.reply.returnedFiles else (); assign remainingImplementation1 := if call1.reply->notEmpty() ? call1.reply.remainingImplementation else (); assign affectedParts1 := if call1.reply->notEmpty() ? call1.reply.affectedParts else (); assign unresolvedDependencies1 := if call1.reply->notEmpty() ? call1.reply.unresolvedDependencies else (); assign blockers1 := if call1.reply->notEmpty() ? call1.reply.blockers else (); assign replyLanguage1 := if call1.reply->notEmpty() ? call1.reply.replyLanguage else (); assign incomplete1 := if call1.reply->notEmpty() ? call1.reply.incomplete else false; assign hasReply1 := call1.reply->notEmpty(); assign executionFault1 := call1.executionFault; assign artifactPaths1 := call1.files.path; assign artifactContents1 := call1.files.contents; }
then action call2 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = false, targetLanguage = "unknown",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));

        }
then action inspect2 { assign returnedFiles2 := if call2.reply->notEmpty() ? call2.reply.returnedFiles else (); assign remainingImplementation2 := if call2.reply->notEmpty() ? call2.reply.remainingImplementation else (); assign affectedParts2 := if call2.reply->notEmpty() ? call2.reply.affectedParts else (); assign unresolvedDependencies2 := if call2.reply->notEmpty() ? call2.reply.unresolvedDependencies else (); assign blockers2 := if call2.reply->notEmpty() ? call2.reply.blockers else (); assign replyLanguage2 := if call2.reply->notEmpty() ? call2.reply.replyLanguage else (); assign incomplete2 := if call2.reply->notEmpty() ? call2.reply.incomplete else false; assign hasReply2 := call2.reply->notEmpty(); assign executionFault2 := call2.executionFault; assign artifactPaths2 := call2.files.path; assign artifactContents2 := call2.files.contents; }
then action call3 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "Rust",
                parts = (new PartEvidence(partName = "Main", behaviourAndDependenciesSpecified = true, fullFileKeys = ("main.rs"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "main.rs", contents = "fn main() {}\n")));
        }
then action inspect3 { assign returnedFiles3 := if call3.reply->notEmpty() ? call3.reply.returnedFiles else (); assign remainingImplementation3 := if call3.reply->notEmpty() ? call3.reply.remainingImplementation else (); assign affectedParts3 := if call3.reply->notEmpty() ? call3.reply.affectedParts else (); assign unresolvedDependencies3 := if call3.reply->notEmpty() ? call3.reply.unresolvedDependencies else (); assign blockers3 := if call3.reply->notEmpty() ? call3.reply.blockers else (); assign replyLanguage3 := if call3.reply->notEmpty() ? call3.reply.replyLanguage else (); assign incomplete3 := if call3.reply->notEmpty() ? call3.reply.incomplete else false; assign hasReply3 := call3.reply->notEmpty(); assign executionFault3 := call3.executionFault; assign artifactPaths3 := call3.files.path; assign artifactContents3 := call3.files.contents; }
then action call4 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = false,
                languageUsable = false, targetLanguage = "C",
                parts = ());

        }
then action inspect4 { assign returnedFiles4 := if call4.reply->notEmpty() ? call4.reply.returnedFiles else (); assign remainingImplementation4 := if call4.reply->notEmpty() ? call4.reply.remainingImplementation else (); assign affectedParts4 := if call4.reply->notEmpty() ? call4.reply.affectedParts else (); assign unresolvedDependencies4 := if call4.reply->notEmpty() ? call4.reply.unresolvedDependencies else (); assign blockers4 := if call4.reply->notEmpty() ? call4.reply.blockers else (); assign replyLanguage4 := if call4.reply->notEmpty() ? call4.reply.replyLanguage else (); assign incomplete4 := if call4.reply->notEmpty() ? call4.reply.incomplete else false; assign hasReply4 := call4.reply->notEmpty(); assign executionFault4 := call4.executionFault; assign artifactPaths4 := call4.files.path; assign artifactContents4 := call4.files.contents; }
then action call5 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Dependent", behaviourAndDependenciesSpecified = false, fullFileKeys = (), fallbackFileKeys = (), missingDependencies = ("Protocol")), new PartEvidence(partName = "Adapter", behaviourAndDependenciesSpecified = false, fullFileKeys = (), fallbackFileKeys = ("adapter.h"), missingDependencies = ("Service")), new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"), new SourceFile(path = "core.h", contents = "int ready(void);\n"), new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect5 { assign returnedFiles5 := if call5.reply->notEmpty() ? call5.reply.returnedFiles else (); assign remainingImplementation5 := if call5.reply->notEmpty() ? call5.reply.remainingImplementation else (); assign affectedParts5 := if call5.reply->notEmpty() ? call5.reply.affectedParts else (); assign unresolvedDependencies5 := if call5.reply->notEmpty() ? call5.reply.unresolvedDependencies else (); assign blockers5 := if call5.reply->notEmpty() ? call5.reply.blockers else (); assign replyLanguage5 := if call5.reply->notEmpty() ? call5.reply.replyLanguage else (); assign incomplete5 := if call5.reply->notEmpty() ? call5.reply.incomplete else false; assign hasReply5 := call5.reply->notEmpty(); assign executionFault5 := call5.executionFault; assign artifactPaths5 := call5.files.path; assign artifactContents5 := call5.files.contents; }
then action call6 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Dependent", behaviourAndDependenciesSpecified = false, fullFileKeys = (), fallbackFileKeys = (), missingDependencies = ("Protocol"))));

        }
then action inspect6 { assign returnedFiles6 := if call6.reply->notEmpty() ? call6.reply.returnedFiles else (); assign remainingImplementation6 := if call6.reply->notEmpty() ? call6.reply.remainingImplementation else (); assign affectedParts6 := if call6.reply->notEmpty() ? call6.reply.affectedParts else (); assign unresolvedDependencies6 := if call6.reply->notEmpty() ? call6.reply.unresolvedDependencies else (); assign blockers6 := if call6.reply->notEmpty() ? call6.reply.blockers else (); assign replyLanguage6 := if call6.reply->notEmpty() ? call6.reply.replyLanguage else (); assign incomplete6 := if call6.reply->notEmpty() ? call6.reply.incomplete else false; assign hasReply6 := call6.reply->notEmpty(); assign executionFault6 := call6.executionFault; assign artifactPaths6 := call6.files.path; assign artifactContents6 := call6.files.contents; }
then action call7 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = ());
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect7 { assign returnedFiles7 := if call7.reply->notEmpty() ? call7.reply.returnedFiles else (); assign remainingImplementation7 := if call7.reply->notEmpty() ? call7.reply.remainingImplementation else (); assign affectedParts7 := if call7.reply->notEmpty() ? call7.reply.affectedParts else (); assign unresolvedDependencies7 := if call7.reply->notEmpty() ? call7.reply.unresolvedDependencies else (); assign blockers7 := if call7.reply->notEmpty() ? call7.reply.blockers else (); assign replyLanguage7 := if call7.reply->notEmpty() ? call7.reply.replyLanguage else (); assign incomplete7 := if call7.reply->notEmpty() ? call7.reply.incomplete else false; assign hasReply7 := call7.reply->notEmpty(); assign executionFault7 := call7.executionFault; assign artifactPaths7 := call7.files.path; assign artifactContents7 := call7.files.contents; }
then action call8 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));

        }
then action inspect8 { assign returnedFiles8 := if call8.reply->notEmpty() ? call8.reply.returnedFiles else (); assign remainingImplementation8 := if call8.reply->notEmpty() ? call8.reply.remainingImplementation else (); assign affectedParts8 := if call8.reply->notEmpty() ? call8.reply.affectedParts else (); assign unresolvedDependencies8 := if call8.reply->notEmpty() ? call8.reply.unresolvedDependencies else (); assign blockers8 := if call8.reply->notEmpty() ? call8.reply.blockers else (); assign replyLanguage8 := if call8.reply->notEmpty() ? call8.reply.replyLanguage else (); assign incomplete8 := if call8.reply->notEmpty() ? call8.reply.incomplete else false; assign hasReply8 := call8.reply->notEmpty(); assign executionFault8 := call8.executionFault; assign artifactPaths8 := call8.files.path; assign artifactContents8 := call8.files.contents; }
then action call9 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect9 { assign returnedFiles9 := if call9.reply->notEmpty() ? call9.reply.returnedFiles else (); assign remainingImplementation9 := if call9.reply->notEmpty() ? call9.reply.remainingImplementation else (); assign affectedParts9 := if call9.reply->notEmpty() ? call9.reply.affectedParts else (); assign unresolvedDependencies9 := if call9.reply->notEmpty() ? call9.reply.unresolvedDependencies else (); assign blockers9 := if call9.reply->notEmpty() ? call9.reply.blockers else (); assign replyLanguage9 := if call9.reply->notEmpty() ? call9.reply.replyLanguage else (); assign incomplete9 := if call9.reply->notEmpty() ? call9.reply.incomplete else false; assign hasReply9 := call9.reply->notEmpty(); assign executionFault9 := call9.executionFault; assign artifactPaths9 := call9.files.path; assign artifactContents9 := call9.files.contents; }
then action call10 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n"), new SourceFile(path = "core.h", contents = "int ready(void);\n"), new SourceFile(path = "extra.h", contents = "int extra(void);\n")));
        }
then action inspect10 { assign returnedFiles10 := if call10.reply->notEmpty() ? call10.reply.returnedFiles else (); assign remainingImplementation10 := if call10.reply->notEmpty() ? call10.reply.remainingImplementation else (); assign affectedParts10 := if call10.reply->notEmpty() ? call10.reply.affectedParts else (); assign unresolvedDependencies10 := if call10.reply->notEmpty() ? call10.reply.unresolvedDependencies else (); assign blockers10 := if call10.reply->notEmpty() ? call10.reply.blockers else (); assign replyLanguage10 := if call10.reply->notEmpty() ? call10.reply.replyLanguage else (); assign incomplete10 := if call10.reply->notEmpty() ? call10.reply.incomplete else false; assign hasReply10 := call10.reply->notEmpty(); assign executionFault10 := call10.executionFault; assign artifactPaths10 := call10.files.path; assign artifactContents10 := call10.files.contents; }
then action call11 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n"), new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n")));
        }
then action inspect11 { assign returnedFiles11 := if call11.reply->notEmpty() ? call11.reply.returnedFiles else (); assign remainingImplementation11 := if call11.reply->notEmpty() ? call11.reply.remainingImplementation else (); assign affectedParts11 := if call11.reply->notEmpty() ? call11.reply.affectedParts else (); assign unresolvedDependencies11 := if call11.reply->notEmpty() ? call11.reply.unresolvedDependencies else (); assign blockers11 := if call11.reply->notEmpty() ? call11.reply.blockers else (); assign replyLanguage11 := if call11.reply->notEmpty() ? call11.reply.replyLanguage else (); assign incomplete11 := if call11.reply->notEmpty() ? call11.reply.incomplete else false; assign hasReply11 := call11.reply->notEmpty(); assign executionFault11 := call11.executionFault; assign artifactPaths11 := call11.files.path; assign artifactContents11 := call11.files.contents; }
then action call12 : GenerateSourceCodeWorkflow {
            in item :>> request = new SourceRequest(modelReadable = true,
                languageUsable = true, targetLanguage = "C",
                parts = (new PartEvidence(partName = "Independent", behaviourAndDependenciesSpecified = true, fullFileKeys = ("core.c", "core.h"), fallbackFileKeys = (), missingDependencies = ())));
            in item :>> emission = new SourceEmission(files = (new SourceFile(path = "core.c", contents = "#include \"core.h\"\nint ready(void) { return 1; }\n"), new SourceFile(path = "core.h", contents = "int ready(void);\n")), failure = "generator failed");
        }
then action inspect12 { assign returnedFiles12 := if call12.reply->notEmpty() ? call12.reply.returnedFiles else (); assign remainingImplementation12 := if call12.reply->notEmpty() ? call12.reply.remainingImplementation else (); assign affectedParts12 := if call12.reply->notEmpty() ? call12.reply.affectedParts else (); assign unresolvedDependencies12 := if call12.reply->notEmpty() ? call12.reply.unresolvedDependencies else (); assign blockers12 := if call12.reply->notEmpty() ? call12.reply.blockers else (); assign replyLanguage12 := if call12.reply->notEmpty() ? call12.reply.replyLanguage else (); assign incomplete12 := if call12.reply->notEmpty() ? call12.reply.incomplete else false; assign hasReply12 := call12.reply->notEmpty(); assign executionFault12 := call12.executionFault; assign artifactPaths12 := call12.files.path; assign artifactContents12 := call12.files.contents; }
then done;
}
}