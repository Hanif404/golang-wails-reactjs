import { Container, Row, Col, Button } from "react-bootstrap"
import DataTable from 'datatables.net-react';
import DT from 'datatables.net-bs5';
import { useState, useEffect } from "react";
import { SyncDetails } from "../../wailsjs/go/sync/App";
import { useParams } from "react-router-dom";

DataTable.use(DT);

function SyncDetail(){
    const [tableData, setTableData] = useState([]);
    const { id } = useParams();
    
    useEffect(() => {
        if(id){
            SyncDetails(Number(id)).then((result:any) => {
                const jsonResult = JSON.parse(result);
                if(jsonResult.status){
                    setTableData(jsonResult.data);
                }
            })
        }
    }, []);

    const columns = [
        { data: 'table_name' },
        { data: 'success_data' },
        { data: 'failed_data' },
        { data: 'message' },
        { 
            data: 'created_at',
            render: (data: any) => {
                if(data == 0){
                    return '';
                }
                const date = new Date(data);
                return date.toLocaleString();
            }
        },
    ];
    return(
        <Container fluid className="mt-3">
            <Row style={{paddingBottom:'10px'}}>
                <Col><Button variant="primary" onClick={() => window.history.back()}>Kembali</Button></Col>
            </Row>
            <Row>
                <Col><h3>Detail Upload</h3></Col>
            </Row>
            <DataTable data={tableData} columns={columns} className="table table-sm table-bordered">
                <thead>
                    <tr>
                        <th>Table Name</th>
                        <th>Success</th>
                        <th>Failed</th>
                        <th>Message</th>
                        <th>Created At</th>
                    </tr>
                </thead>
            </DataTable>
        </Container>
    )
}
export default SyncDetail