
package ArtifactFixture {
    private import ScalarValues::*;
    item def Product { attribute count : Integer; }
    port def ProductWire {
        in item command : Product;
        out item result : Product;
    }
    part def Worker { port work : ProductWire; }
    part def System { part selected : Worker; }
}
