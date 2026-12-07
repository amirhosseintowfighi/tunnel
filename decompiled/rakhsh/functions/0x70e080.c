// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*batchUDPConn).ReadFrom
// address: 0x70e080
// body: available
// range: 0x70e080-0x70e499 inclusive
// range: 0x70e4a0-0x70e6d3 inclusive
// range: 0x70e6fc-0x70e72d inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x70e6cf to 0x41da20 runtime::runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070e2d8) */
/* WARNING: Removing unreachable block (ram,0x0070e42d) */
/* WARNING: Removing unreachable block (ram,0x0070e3b2) */
/* Golang function info: {@address 00a62548 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:44
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*batchUDPConn).ReadFrom(8,
   struct? {8, 8, 8}) ???
   Golang signature [from_rtti_method]: func (*batchUDPConn) ReadFrom([]uint8) (int, net.Addr,
   error)
   Golang method in type {@address 00813ea0 *carrier.batchUDPConn} */

multireturn_int_net_Addr_error_
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___batchUDPConn__ReadFrom
          (pxcloud_next_internal_carrier_batchUDPConn *self,__uint8 param_2)

{
  error *peVar1;
  __uint8 *p_Var2;
  uint uVar3;
  uint8 *puVar4;
  net_Addr_itab *pnVar5;
  unsafe_Pointer pvVar6;
  undefined1 auVar7 [40];
  undefined1 auVar8 [40];
  undefined1 auVar9 [40];
  undefined1 auVar10 [40];
  undefined1 auVar11 [40];
  undefined *puVar12;
  undefined *puVar13;
  undefined8 uVar14;
  undefined8 uVar15;
  byte bVar16;
  uint uVar17;
  int iVar18;
  internal_abi_StructType *have;
  uint uVar19;
  internal_abi_StructType *want;
  internal_abi_StructType *extraout_R8;
  bool bVar20;
  internal_abi_StructType *piVar21;
  int *piVar22;
  undefined1 auVar23 [16];
  time_Time self_00;
  multireturn_int_error_ mVar24;
  multireturn_int_net_Addr_error_ mVar25;
  __golang_org_x_net_internal_socket_Message _Var26;
  pxcloud_next_internal_carrier_batchUDPConn *self_spill;
  __uint8 param_2_spill;
  internal_abi_StructType *local_40;
  int *piStack_38;
  golang_org_x_net_internal_socket_Message *local_30;
  int local_28;
  code *local_20;
  sync_Mutex *local_18;
  internal_abi_StructType *local_10;
  
  piVar21 = (internal_abi_StructType *)0x0;
  piVar22 = (int *)0x0;
  while (&local_40 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  LOCK();
  bVar20 = (self->readMu).mu.state == 0;
  if (bVar20) {
    (self->readMu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar20) {
    local_10 = piVar21;
    internal/sync::internal_sync___Mutex__lockSlow(&(self->readMu).mu);
  }
  local_20 = pxcloud_next_internal_carrier___batchUDPConn__ReadFrom_deferwrap1;
  local_18 = &self->readMu;
  local_10 = (internal_abi_StructType *)&local_20;
  while( true ) {
    puVar13 = PTR_DAT_00b25e08;
    puVar12 = PTR_internal_poll_errNetClosing__implements__error__itab_00b25e00;
    if ((self->closed).v != 0) {
      (**(code **)local_10)();
      auVar11._24_8_ = puVar13;
      auVar11._16_8_ = puVar12;
      auVar11._8_8_ = piVar22;
      auVar11._0_8_ = piVar21;
      auVar11._32_8_ = 0;
      return (multireturn_int_net_Addr_error_)(auVar11 << 0x40);
    }
    local_40 = (internal_abi_StructType *)(self->readDeadline).v.tab;
    if ((local_40 == (internal_abi_StructType *)0x0) ||
       (local_40 == (internal_abi_StructType *)&DAT_00b5670b)) {
      local_40 = piVar21;
      piStack_38 = piVar22;
    }
    else {
      piStack_38 = (self->readDeadline).v.data;
    }
    want = &time::time_Time___Struct_type;
    have = local_40;
    if (local_40 != &time::time_Time___Struct_type) goto LAB_0070e6c5;
    if ((*piStack_38 == 0) && (piStack_38[1] == 0)) {
      bVar16 = 0;
    }
    else {
      local_28 = piStack_38[2];
      self_00 = time::time_Now();
      bVar16 = time::time_Time_Before(self_00);
      bVar16 = bVar16 ^ 1;
    }
    uVar15 = DAT_00b343c8;
    uVar14 = DAT_00b343c0;
    if (bVar16 != 0) {
      (**(code **)local_10)();
      auVar10._24_8_ = uVar15;
      auVar10._16_8_ = uVar14;
      auVar10._8_8_ = piVar22;
      auVar10._0_8_ = piVar21;
      auVar10._32_8_ = 0;
      return (multireturn_int_net_Addr_error_)(auVar10 << 0x40);
    }
    uVar17 = self->index;
    if ((int)uVar17 < self->count) break;
    peVar1 = &self->pendingErr;
    if (peVar1->tab != (error_itab *)0x0) {
      (self->pendingErr).tab = (error_itab *)0x0;
      (self->pendingErr).data = (unsafe_Pointer)0x0;
      (**(code **)local_10)();
      auVar8._8_8_ = piVar22;
      auVar8._0_8_ = piVar21;
      auVar8._16_8_ = peVar1->tab;
      auVar8._24_8_ = peVar1->data;
      auVar8._32_8_ = 0;
      return (multireturn_int_net_Addr_error_)(auVar8 << 0x40);
    }
    self->index = 0;
    local_30 = self->messages;
    _Var26.len = 0x40;
    _Var26.array = local_30;
    _Var26.cap = 0x40;
    mVar24 = golang.org/x/net/ipv4::golang_org_x_net_ipv4___payloadHandler__ReadBatch
                       (&self->batch->payloadHandler,_Var26,0);
    uVar17 = mVar24.~r0;
    auVar23 = mVar24._0_16_;
    self->count = uVar17;
    (self->pendingErr).tab = mVar24.~r1.tab;
    (self->pendingErr).data = mVar24.~r1.data;
    if (1 < (int)uVar17) {
      if (0x40 < uVar17) goto LAB_0070e6b6;
      iVar18 = pxcloud_next_internal_carrier_orderDTLSBatch(local_30,uVar17,0x40);
      if (0 < iVar18) {
        LOCK();
        (self->reorderedBatches).v = (self->reorderedBatches).v + 1;
        UNLOCK();
        LOCK();
        (self->reorderMoves).v = (self->reorderMoves).v + iVar18;
        UNLOCK();
      }
    }
    LOCK();
    (self->calls).v = (self->calls).v + 1;
    UNLOCK();
    if (0 < self->count) {
      LOCK();
      (self->packets).v = (self->packets).v + self->count;
      UNLOCK();
    }
    if (self->count < 1) {
      peVar1 = &self->pendingErr;
      if (peVar1->tab != (error_itab *)0x0) {
        (self->pendingErr).tab = (error_itab *)0x0;
        (self->pendingErr).data = (unsafe_Pointer)0x0;
        (**(code **)local_10)();
        auVar7._8_8_ = piVar22;
        auVar7._0_8_ = piVar21;
        auVar7._16_8_ = peVar1->tab;
        auVar7._24_8_ = peVar1->data;
        auVar7._32_8_ = 0;
        return (multireturn_int_net_Addr_error_)(auVar7 << 0x40);
      }
    }
  }
  if (uVar17 < 0x40) {
    self->index = uVar17 + 1;
    puVar13 = PTR_gostr_short_buffer_00b25a08;
    puVar12 = PTR__errors_errorString__implements__error__itab_00b25a00;
    if (((dword)self->messages[uVar17].Flags >> 5 & 1) != 0) {
      pnVar5 = self->messages[uVar17].Addr.tab;
      pvVar6 = self->messages[uVar17].Addr.data;
      (**(code **)local_10)();
      auVar9._24_8_ = puVar13;
      auVar9._16_8_ = puVar12;
      auVar9._8_8_ = pvVar6;
      auVar9._0_8_ = pnVar5;
      auVar9._32_8_ = 0;
      return (multireturn_int_net_Addr_error_)(auVar9 << 0x40);
    }
    p_Var2 = self->messages[uVar17].Buffers.array;
    uVar3 = self->messages[uVar17].N;
    if (self->messages[uVar17].Buffers.len != 0) {
      if (uVar3 <= (uint)p_Var2->cap) {
        puVar4 = p_Var2->array;
        uVar19 = param_2.len;
        if ((int)uVar3 < param_2.len) {
          uVar19 = uVar3;
        }
        if (param_2.array != puVar4) {
          runtime::runtime_memmove(param_2.array,puVar4);
        }
        pnVar5 = self->messages[uVar17].Addr.tab;
        pvVar6 = self->messages[uVar17].Addr.data;
        (**(code **)local_10)();
        mVar25.~r2.data = piVar22;
        mVar25.~r2.tab = (error_itab *)piVar21;
        mVar25.~r1.tab = pnVar5;
        mVar25.~r0 = uVar19;
        mVar25.~r1.data = pvVar6;
        return mVar25;
      }
      runtime::runtime_panicBounds();
    }
    runtime::runtime_panicBounds();
  }
  auVar23 = runtime::runtime_panicBounds(0x40);
LAB_0070e6b6:
  have = (internal_abi_StructType *)runtime::runtime_panicBounds(auVar23._0_8_,auVar23._8_8_,0x40);
  want = extraout_R8;
LAB_0070e6c5:
                    /* WARNING: Subroutine does not return */
  runtime::runtime_panicdottypeE(&have->Type,&want->Type,&interface______Interface_type.Type);
}

