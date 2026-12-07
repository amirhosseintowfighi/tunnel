// rea decompile_all
// name: main.(*flowQueue).take
// address: 0x6d7500
// body: available
// range: 0x6d7500-0x6d7946 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d7902 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Ghidra Listing reports a terminal call at 0x6d7914 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__take(main_flowQueue *q,int lane,int budget,__uint8 packet,bool pending)

{
  undefined8 *puVar1;
  uint uVar2;
  func___time_Time *pfVar3;
  undefined8 uVar4;
  time_Duration ~r0;
  int extraout_RAX;
  container_list_Element *extraout_RAX_00;
  container_list_Element *extraout_RAX_01;
  undefined8 extraout_RAX_02;
  main_flowQueue *extraout_RAX_03;
  main_packetFlow *flow;
  int extraout_RCX;
  main_flowQueue *extraout_RBX;
  main_flowQueue *extraout_RBX_00;
  main_flowQueue *extraout_RBX_01;
  main_flowQueue *extraout_RBX_02;
  main_flowQueue *extraout_RBX_03;
  uint extraout_RBX_04;
  undefined1 *puVar5;
  undefined1 *unaff_RBP;
  undefined1 *puVar6;
  int *piVar7;
  int iVar8;
  bool bVar9;
  container_list_List *pcVar10;
  container_list_Element *extraout_R8;
  container_list_Element *extraout_R8_00;
  container_list_Element *extraout_R8_01;
  container_list_Element *extraout_R8_02;
  container_list_Element *extraout_R8_03;
  container_list_Element *pcVar11;
  int iVar12;
  container_list_Element *extraout_R9;
  container_list_Element *extraout_R9_00;
  container_list_Element *extraout_R9_01;
  container_list_Element *extraout_R9_02;
  container_list_Element *extraout_R9_03;
  container_list_Element *pcVar13;
  void *pvVar14;
  container_list_Element *extraout_R10;
  container_list_Element *extraout_R10_00;
  container_list_Element *extraout_R10_01;
  container_list_Element *pcVar15;
  undefined8 extraout_R10_02;
  undefined8 extraout_R10_03;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  container_list_Element *pcVar16;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  internal_abi_Type *extraout_R11_04;
  internal_abi_Type *piVar17;
  internal_abi_Type *want;
  int unaff_R14;
  
  do {
                    /* Unresolved local var: int * burst@[???]
                       Unresolved local var: container/list.List * acks@[???] */
    puVar5 = (undefined1 *)register0x00000020;
    puVar6 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x28)) {
      puVar6 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      puVar5 = (undefined1 *)((int)register0x00000020 + -0xa8);
      piVar7 = &q->ackBurst;
      if (lane == 2) {
        piVar7 = &q->extraAckBurst;
        pcVar10 = &q->extraAcks;
      }
      else {
        pcVar10 = &q->acks;
      }
      *(main_flowQueue **)((int)register0x00000020 + 8) = q;
      *(int *)((int)register0x00000020 + 0x10) = lane;
      *(container_list_List **)((int)register0x00000020 + -0x50) = pcVar10;
      *(int **)((int)register0x00000020 + -0x10) = piVar7;
                    /* Unresolved local var: int work@[???] */
      iVar12 = lane * 0x30;
      *(int *)((int)register0x00000020 + -0x58) = iVar12;
      while ((uint)lane < 3) {
        if (*(int *)((int)&q->order[0].len + iVar12) == 0) {
          return;
        }
        if (budget < 1) {
          return;
        }
        if ((lane == 1) || (pcVar10->len == 0)) {
          bVar9 = false;
        }
        else {
          bVar9 = *piVar7 < 4;
        }
        iVar12 = *(int *)((int)&q->order[0].root.next + iVar12);
        piVar17 = *(internal_abi_Type **)(iVar12 + 0x18);
        want = (internal_abi_Type *)&DAT_00a488a8;
        if (piVar17 != (internal_abi_Type *)&DAT_00a488a8) {
                    /* WARNING: Subroutine does not return */
          *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d7919;
          runtime_panicdottypeE
                    (piVar17,(internal_abi_Type *)&DAT_00a488a8,(internal_abi_Type *)&DAT_00a8ef88);
        }
        pvVar14 = *(void **)(iVar12 + 0x20);
        if (bVar9 != false) {
          if (pcVar10->len == 0) {
            pcVar13 = (container_list_Element *)0x0;
          }
          else {
            pcVar13 = (pcVar10->root).next;
          }
          piVar17 = (pcVar13->Value)._type;
          if (piVar17 != (internal_abi_Type *)&DAT_00a488a8) goto LAB_006d78f5;
          pvVar14 = (pcVar13->Value).data;
        }
        uVar2 = *(uint *)((int)pvVar14 + 0x30);
        if (*(uint *)((int)pvVar14 + 0x20) <= uVar2) {
          *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d78f5;
          runtime_panicBounds();
          piVar17 = extraout_R11_04;
LAB_006d78f5:
                    /* WARNING: Subroutine does not return */
          *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d7907;
          runtime_panicdottypeE(piVar17,want,(internal_abi_Type *)&DAT_00a8ef88);
        }
        *(bool *)((int)register0x00000020 + -0x71) = bVar9;
        *(void **)((int)register0x00000020 + -0x18) = pvVar14;
        *(int *)((int)register0x00000020 + -0x68) = budget;
        iVar12 = *(int *)((int)pvVar14 + 0x18);
        iVar8 = uVar2 * 0x30;
        puVar1 = (undefined8 *)(iVar12 + iVar8);
        *(uint *)((int)register0x00000020 + -0x70) = (uint)(lane == 1);
        *(undefined8 *)((int)register0x00000020 + -0x60) = *(undefined8 *)(iVar12 + 8 + iVar8);
        uVar4 = puVar1[1];
        *(undefined8 *)((int)register0x00000020 + -0x48) = *puVar1;
        *(undefined8 *)((int)register0x00000020 + -0x40) = uVar4;
        uVar4 = puVar1[3];
        *(undefined8 *)((int)register0x00000020 + -0x38) = puVar1[2];
        *(undefined8 *)((int)register0x00000020 + -0x30) = uVar4;
        uVar4 = puVar1[5];
        *(undefined8 *)((int)register0x00000020 + -0x28) = puVar1[4];
        *(undefined8 *)((int)register0x00000020 + -0x20) = uVar4;
        pfVar3 = *q->now;
        *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d76a7;
        ~r0 = (*pfVar3)(*(time_Time *)((int)register0x00000020 + -0xa8));
        *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d76c5;
        time_Time_Sub(*(time_Time *)((int)register0x00000020 + -0xa8),
                      *(time_Time *)((int)register0x00000020 + -0x90),~r0);
        q = *(main_flowQueue **)((int)register0x00000020 + 8);
        if (q->age[*(int *)((int)register0x00000020 + -0x70)] < extraout_RAX) {
          *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d783f;
          main___flowQueue__drop
                    (q,*(int *)((int)register0x00000020 + 0x10),
                     *(main_packetFlow **)((int)register0x00000020 + -0x18),
                     *(string *)((int)register0x00000020 + -0xa8));
          q = *(main_flowQueue **)((int)register0x00000020 + 8);
        }
        else {
          if (*(char *)((int)register0x00000020 + -0x71) != '\0') {
            flow = *(main_packetFlow **)((int)register0x00000020 + -0x18);
LAB_006d7859:
            *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d7869;
            main___flowQueue__pop
                      (q,*(int *)((int)register0x00000020 + 0x10),flow,
                       *(__uint8 *)((int)register0x00000020 + -0xa8));
            iVar8 = *(int *)(*(int *)((int)register0x00000020 + -0x18) + 0x40) -
                    *(int *)((int)register0x00000020 + -0x60);
            iVar12 = 0;
            if (0 < iVar8) {
              iVar12 = iVar8;
            }
            *(int *)(*(int *)((int)register0x00000020 + -0x18) + 0x40) = iVar12;
            if (*(int *)((int)register0x00000020 + 0x10) != 1) {
              if (*(char *)((int)register0x00000020 + -0x71) == '\0') {
                **(undefined8 **)((int)register0x00000020 + -0x10) = 0;
              }
              else {
                **(int **)((int)register0x00000020 + -0x10) =
                     **(int **)((int)register0x00000020 + -0x10) + 1;
              }
            }
            return;
          }
          flow = *(main_packetFlow **)((int)register0x00000020 + -0x18);
          if (*(int *)((int)register0x00000020 + -0x60) <= flow->deficit) goto LAB_006d7859;
          flow->deficit = flow->deficit + 0x578;
          pcVar13 = flow->order;
          if ((pcVar13->list ==
               (container_list_List *)
               ((int)&q->order[0].root.next + *(int *)((int)register0x00000020 + -0x58))) &&
             (pcVar11 = *(container_list_Element **)
                         ((int)&q->order[0].root.prev + *(int *)((int)register0x00000020 + -0x58)),
             pcVar11 != pcVar13)) {
            pcVar15 = pcVar13->prev;
            pcVar16 = pcVar13->next;
            if (runtime_writeBarrier._0_4_ != 0) {
              pcVar13 = pcVar15->next;
              *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d7768;
              runtime_gcWriteBarrier2();
              *extraout_R11 = extraout_RAX_00;
              extraout_R11[1] = pcVar13;
              q = extraout_RBX;
              pcVar11 = extraout_R8;
              pcVar13 = extraout_R9;
              pcVar15 = extraout_R10;
              pcVar16 = extraout_RAX_00;
            }
            pcVar15->next = pcVar16;
            pcVar15 = pcVar13->next;
            pcVar16 = pcVar13->prev;
            if (runtime_writeBarrier._0_4_ != 0) {
              pcVar11 = pcVar15->prev;
              pcVar13 = pcVar13->prev;
              *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d7798;
              runtime_gcWriteBarrier4();
              *extraout_R11_00 = extraout_RAX_01;
              extraout_R11_00[1] = pcVar11;
              extraout_R11_00[2] = extraout_R8_00;
              extraout_R11_00[3] = pcVar13;
              q = extraout_RBX_00;
              pcVar11 = extraout_R8_00;
              pcVar13 = extraout_R9_00;
              pcVar15 = extraout_R10_00;
              pcVar16 = extraout_RAX_01;
            }
            pcVar15->prev = pcVar16;
            pcVar13->prev = pcVar11;
            pcVar15 = pcVar11->next;
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d77c9;
              runtime_gcWriteBarrier2();
              *extraout_R11_01 = extraout_R10_01;
              extraout_R11_01[1] = extraout_RAX_02;
              q = extraout_RBX_01;
              pcVar11 = extraout_R8_01;
              pcVar13 = extraout_R9_01;
              pcVar15 = extraout_R10_01;
            }
            pcVar13->next = pcVar15;
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d77e7;
              runtime_gcWriteBarrier2();
              *extraout_R11_02 = extraout_R9_02;
              extraout_R11_02[1] = extraout_R10_02;
              q = extraout_RBX_02;
              pcVar11 = extraout_R8_02;
              pcVar13 = extraout_R9_02;
            }
            pcVar11->next = pcVar13;
            pcVar11 = pcVar13->next;
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d780b;
              runtime_gcWriteBarrier2();
              *extraout_R11_03 = extraout_R9_03;
              extraout_R11_03[1] = extraout_R10_03;
              q = extraout_RBX_03;
              pcVar11 = extraout_R8_03;
              pcVar13 = extraout_R9_03;
            }
            pcVar11->prev = pcVar13;
          }
        }
        budget = *(int *)((int)register0x00000020 + -0x68) + -1;
                    /* Unresolved local var: main.packetFlow * flow@[???]
                       Unresolved local var: main.queuedPacket head@[???]
                       Unresolved local var: bool expedited@[???] */
        piVar7 = *(int **)((int)register0x00000020 + -0x10);
        pcVar10 = *(container_list_List **)((int)register0x00000020 + -0x50);
        iVar12 = *(int *)((int)register0x00000020 + -0x58);
        lane = *(uint *)((int)register0x00000020 + 0x10);
      }
      *(undefined8 *)((int)register0x00000020 + -0xb0) = 0x6d791e;
      runtime_panicBounds();
      q = extraout_RAX_03;
      budget = extraout_RCX;
      lane = extraout_RBX_04;
    }
    *(main_flowQueue **)(puVar5 + 8) = q;
    *(int *)(puVar5 + 0x10) = lane;
    *(int *)(puVar5 + 0x18) = budget;
    *(undefined8 *)(puVar5 + -8) = 0x6d7933;
    runtime_morestack_noctxt();
    q = *(main_flowQueue **)(puVar5 + 8);
    lane = *(int *)(puVar5 + 0x10);
    budget = *(int *)(puVar5 + 0x18);
    register0x00000020 = (BADSPACEBASE *)puVar5;
    unaff_RBP = puVar6;
  } while( true );
}

