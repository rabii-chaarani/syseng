package UC06Trace {
        private import ScalarValues::*;
        private import SysengUC06Workflow::*;
        private import SysengUC06Evidence::*;
        action exercise {
    out attribute actions0 : String[*];
out attribute outcomes0 : String[*];
out attribute functions0 : String[*];
out attribute gaps0 : String[*];
out attribute clarification0 : String[*];
out attribute observation0 : String[*];
out attribute expected0 : String[*];
out attribute actions1 : String[*];
out attribute outcomes1 : String[*];
out attribute functions1 : String[*];
out attribute gaps1 : String[*];
out attribute clarification1 : String[*];
out attribute observation1 : String[*];
out attribute expected1 : String[*];
out attribute actions2 : String[*];
out attribute outcomes2 : String[*];
out attribute functions2 : String[*];
out attribute gaps2 : String[*];
out attribute clarification2 : String[*];
out attribute observation2 : String[*];
out attribute expected2 : String[*];
out attribute actions3 : String[*];
out attribute outcomes3 : String[*];
out attribute functions3 : String[*];
out attribute gaps3 : String[*];
out attribute clarification3 : String[*];
out attribute observation3 : String[*];
out attribute expected3 : String[*];
out attribute actions4 : String[*];
out attribute outcomes4 : String[*];
out attribute functions4 : String[*];
out attribute gaps4 : String[*];
out attribute clarification4 : String[*];
out attribute observation4 : String[*];
out attribute expected4 : String[*];
out attribute actions5 : String[*];
out attribute outcomes5 : String[*];
out attribute functions5 : String[*];
out attribute gaps5 : String[*];
out attribute clarification5 : String[*];
out attribute observation5 : String[*];
out attribute expected5 : String[*];
out attribute actions6 : String[*];
out attribute outcomes6 : String[*];
out attribute functions6 : String[*];
out attribute gaps6 : String[*];
out attribute clarification6 : String[*];
out attribute observation6 : String[*];
out attribute expected6 : String[*];
out attribute actions7 : String[*];
out attribute outcomes7 : String[*];
out attribute functions7 : String[*];
out attribute gaps7 : String[*];
out attribute clarification7 : String[*];
out attribute observation7 : String[*];
out attribute expected7 : String[*];
out attribute actions8 : String[*];
out attribute outcomes8 : String[*];
out attribute functions8 : String[*];
out attribute gaps8 : String[*];
out attribute clarification8 : String[*];
out attribute observation8 : String[*];
out attribute expected8 : String[*];
first start;
then action call0 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = (), symptoms = ());
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()));
        }
then action inspect0 { assign actions0 := call0.context.actions; assign outcomes0 := call0.context.outcomes; assign functions0 := call0.context.functions; assign gaps0 := call0.context.gaps; assign clarification0 := call0.clarification; assign observation0 := call0.context.comparisons.observation; assign expected0 := call0.context.comparisons.expected; }
then action call1 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("unknown"), symptoms = ());
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()));
        }
then action inspect1 { assign actions1 := call1.context.actions; assign outcomes1 := call1.context.outcomes; assign functions1 := call1.context.functions; assign gaps1 := call1.context.gaps; assign clarification1 := call1.clarification; assign observation1 := call1.context.comparisons.observation; assign expected1 := call1.context.comparisons.expected; }
then action call2 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ());
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start"), outcomes = ("ready"), functions = (), gaps = ("missing function")));
        }
then action inspect2 { assign actions2 := call2.context.actions; assign outcomes2 := call2.context.outcomes; assign functions2 := call2.context.functions; assign gaps2 := call2.context.gaps; assign clarification2 := call2.clarification; assign observation2 := call2.context.comparisons.observation; assign expected2 := call2.context.comparisons.expected; }
then action call3 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck"));
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()));
        }
then action inspect3 { assign actions3 := call3.context.actions; assign outcomes3 := call3.context.outcomes; assign functions3 := call3.context.functions; assign gaps3 := call3.context.gaps; assign clarification3 := call3.clarification; assign observation3 := call3.context.comparisons.observation; assign expected3 := call3.context.comparisons.expected; }
then action call4 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ("different"));
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()));
        }
then action inspect4 { assign actions4 := call4.context.actions; assign outcomes4 := call4.context.outcomes; assign functions4 := call4.context.functions; assign gaps4 := call4.context.gaps; assign clarification4 := call4.clarification; assign observation4 := call4.context.comparisons.observation; assign expected4 := call4.context.comparisons.expected; }
then action call5 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ());
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start", "finish"), outcomes = ("ready", "closed"), functions = ("open", "close"), gaps = ()));
        }
then action inspect5 { assign actions5 := call5.context.actions; assign outcomes5 := call5.context.outcomes; assign functions5 := call5.context.functions; assign gaps5 := call5.context.gaps; assign clarification5 := call5.clarification; assign observation5 := call5.context.comparisons.observation; assign expected5 := call5.context.comparisons.expected; }
then action call6 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck"));
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start"), outcomes = ("ready"), functions = (), gaps = ("missing function")));
        }
then action inspect6 { assign actions6 := call6.context.actions; assign outcomes6 := call6.context.outcomes; assign functions6 := call6.context.functions; assign gaps6 := call6.context.gaps; assign clarification6 := call6.clarification; assign observation6 := call6.context.comparisons.observation; assign expected6 := call6.context.comparisons.expected; }
then action call7 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ());
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (new SymptomRelation(observation = "stuck", expected = "ready")), actions = ("start"), outcomes = ("ready"), functions = (), gaps = ("missing function")));
        }
then action inspect7 { assign actions7 := call7.context.actions; assign outcomes7 := call7.context.outcomes; assign functions7 := call7.context.functions; assign gaps7 := call7.context.gaps; assign clarification7 := call7.clarification; assign observation7 := call7.context.comparisons.observation; assign expected7 := call7.context.comparisons.expected; }
then action call8 : InvestigateFeatureWorkflow {
            in item :>> request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck"));
            in item :>> features = (new FeatureEvidence(selectionKey = "Old", relations = (), actions = ("old action"), outcomes = ("old outcome"), functions = ("old function"), gaps = ()), new FeatureEvidence(selectionKey = "A", relations = (), actions = (), outcomes = (), functions = (), gaps = ("missing behaviour", "missing implementation")));
        }
then action inspect8 { assign actions8 := call8.context.actions; assign outcomes8 := call8.context.outcomes; assign functions8 := call8.context.functions; assign gaps8 := call8.context.gaps; assign clarification8 := call8.clarification; assign observation8 := call8.context.comparisons.observation; assign expected8 := call8.context.comparisons.expected; }
then done;
}
}