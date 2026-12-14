package modeladapter_test

const scenarioExecutionModel = `package ScenarioExecutionFixture {
    private import ScalarValues::Integer;
    action def Drive {
        in attribute left : Integer;
        in attribute right : Integer;
        attribute tens : Integer;
        out attribute combined : Integer;
        first start;
        then action readFirst { assign tens := left * 10; }
        then action combine { assign combined := tens + right; }
        then done;
    }
}
`
